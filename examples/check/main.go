// Command check connects to the Chromium container over CDP, loads a page,
// prints its title, URL and HTML size, then saves a screenshot.
//
// The container must be running first (make compose-up).
//
// go run ./check -addr http://localhost:9222 https://www.wikipedia.org
// go run ./check -addr http://localhost:9222 -output wikipedia.png https://example.com
// go run ./check -addr http://localhost:9222 -proxy socks5://host.docker.internal:2443 https://pixelscan.net/bot-check
// go run ./check -addr http://localhost:9222 -proxy socks5://host.docker.internal:2443 https://www.browserscan.net/ru
// go run ./check -addr http://localhost:9222 -proxy socks5://host.docker.internal:2443 https://fingerprint-scan.com
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/rod/lib/utils"

	"github.com/yvv4git/browser-chromium/examples/internal/cdp"
)

const stealthScript = `
delete Navigator.prototype.webdriver;

const pluginData = [
  ['Chrome PDF Plugin', 'internal-pdf-viewer', 'Portable Document Format', 'application/x-google-chrome-pdf', 'pdf'],
  ['Chrome PDF Viewer', 'mhjfbmdgcfjbbpaeojofohoefgiehjai', '', 'application/pdf', 'pdf'],
  ['Chromium PDF Plugin', 'internal-pdf-viewer', 'Portable Document Format', 'application/x-google-chrome-pdf', 'pdf'],
  ['Chromium PDF Viewer', 'mhjfbmdgcfjbbpaeojofohoefgiehjai', '', 'application/pdf', 'pdf'],
  ['Native Client', 'internal-nacl-plugin', '', 'application/x-nacl', 'nexe'],
];

const mimeObjs = [];
const pluginObjs = pluginData.map(([name, filename, description, type, suffixes]) => {
  const mime = Object.create(MimeType.prototype);
  Object.defineProperties(mime, {
    type: { value: type },
    description: { value: description },
    suffixes: { value: suffixes },
    enabledPlugin: { get: () => plugin },
  });
  mimeObjs.push(mime);
  const plugin = Object.create(Plugin.prototype);
  Object.defineProperties(plugin, {
    name: { value: name },
    filename: { value: filename },
    description: { value: description },
    length: { value: 1 },
    item: { value: (i) => (i === 0 ? mime : null) },
    namedItem: { value: (n) => (n === type ? mime : null) },
    0: { value: mime },
  });
  return plugin;
});

const plugins = Object.create(PluginArray.prototype);
Object.defineProperties(plugins, {
  length: { value: pluginObjs.length },
  item: { value: (i) => pluginObjs[i] ?? null },
  namedItem: { value: (n) => pluginObjs.find((p) => p.name === n) ?? null },
  refresh: { value: () => {} },
});
pluginObjs.forEach((p, i) => Object.defineProperty(plugins, i, { value: p }));

const mimeTypes = Object.create(MimeTypeArray.prototype);
Object.defineProperties(mimeTypes, {
  length: { value: mimeObjs.length },
  item: { value: (i) => mimeObjs[i] ?? null },
  namedItem: { value: (n) => mimeObjs.find((m) => m.type === n) ?? null },
});
mimeObjs.forEach((m, i) => Object.defineProperty(mimeTypes, i, { value: m }));

Object.defineProperty(Navigator.prototype, 'plugins', {
  configurable: true,
  enumerable: true,
  writable: false,
  value: plugins,
});
Object.defineProperty(Navigator.prototype, 'mimeTypes', {
  configurable: true,
  enumerable: true,
  writable: false,
  value: mimeTypes,
});
`

func main() {
	addr := flag.String("addr", "http://localhost:9222", "CDP endpoint of the Chromium container")
	output := flag.String("output", "check.png", "screenshot output file (relative to examples/check/output/)")
	proxy := flag.String("proxy", "", "proxy URL (socks5://, socks5h:// or http://), empty = direct")
	scroll := flag.Bool("scroll", false, "scroll to the bottom before capturing the screenshot")
	full := flag.Bool("full", true, "capture the full page (-full=false: viewport only)")
	stealth := flag.Bool("stealth", true, "mask navigator.webdriver and plugins (-stealth=false: disable)")
	wait := flag.Int("wait", 10, "seconds to wait after the page is loaded")
	flag.Parse()

	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	target := flag.Arg(0)

	outputDir, shotPath, err := resolveOutputPaths(*output)
	if err != nil {
		log.Fatalf("output path: %v", err)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("create output dir: %v", err)
	}

	browser := cdp.Connect(*addr)

	if *proxy != "" {
		id, err := proto.TargetCreateBrowserContext{ProxyServer: *proxy}.Call(browser)
		if err != nil {
			log.Fatalf("create browser context: %v", err)
		}
		defer func() {
			_ = proto.TargetDisposeBrowserContext{BrowserContextID: id.BrowserContextID}.Call(browser)
		}()

		incognito := *browser
		incognito.BrowserContextID = id.BrowserContextID
		browser = &incognito
		log.Printf("proxy: %s", *proxy)
	}

	page := browser.MustPage()
	defer page.MustClose()

	if *stealth {
		page.MustEvalOnNewDocument(stealthScript)
	}
	page.MustNavigate(target).MustWaitLoad()

	_ = page.WaitStable(500 * time.Millisecond)

	log.Printf("page loaded, waiting %d seconds", *wait)
	time.Sleep(time.Duration(*wait) * time.Second)

	info := page.MustInfo()
	fmt.Printf("title: %s\n", info.Title)
	fmt.Printf("url:   %s\n", info.URL)

	html, err := page.HTML()
	if err != nil {
		log.Fatalf("html: %v", err)
	}
	fmt.Printf("html:  %d bytes\n", len(html))

	htmlPath := filepath.Join(outputDir, "page.html")
	if err := os.WriteFile(htmlPath, []byte(html), 0644); err != nil {
		log.Fatalf("write %s: %v", htmlPath, err)
	}
	fmt.Printf("html saved:  %s\n", htmlPath)

	if *scroll {
		_, err := page.Eval(`() => {
			document.documentElement.style.scrollBehavior = "auto"
			document.body.style.scrollBehavior = "auto"
		}`)
		if err != nil {
			log.Fatalf("scroll setup: %v", err)
		}
		for range 50 {
			res, err := page.Eval(`() => {
				const before = window.scrollY
				window.scrollTo(0, before + window.innerHeight)
				return {
					moved: window.scrollY > before,
					done: window.scrollY + window.innerHeight >= document.documentElement.scrollHeight
				}
			}`)
			if err != nil {
				log.Fatalf("scroll: %v", err)
			}
			state, _ := res.Value.Val().(map[string]interface{})
			moved, _ := state["moved"].(bool)
			done, _ := state["done"].(bool)
			if !moved || done {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		_ = page.WaitStable(500 * time.Millisecond)
	}

	if *full {
		data, err := page.Screenshot(true, nil)
		if err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		if err := utils.OutputFile(shotPath, data); err != nil {
			log.Fatalf("write %s: %v", shotPath, err)
		}
	} else {
		page.MustScreenshot(shotPath)
	}
	fmt.Printf("screenshot saved: %s\n", shotPath)
}

func resolveOutputPaths(name string) (string, string, error) {
	if filepath.IsAbs(name) {
		return filepath.Dir(name), name, nil
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", "", errors.New("locate source file")
	}
	dir := filepath.Join(filepath.Dir(file), "output")
	return dir, filepath.Join(dir, name), nil
}
