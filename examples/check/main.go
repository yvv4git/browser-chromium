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

func main() {
	addr := flag.String("addr", "http://localhost:9222", "CDP endpoint of the Chromium container")
	output := flag.String("output", "check.png", "screenshot output file (relative to examples/check/output/)")
	proxy := flag.String("proxy", "", "proxy URL (socks5://, socks5h:// or http://), empty = direct")
	scroll := flag.Bool("scroll", false, "scroll to the bottom before capturing the screenshot")
	full := flag.Bool("full", true, "capture the full page (-full=false: viewport only)")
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

	page := browser.MustPage(target).MustWaitLoad()
	defer page.MustClose()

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
