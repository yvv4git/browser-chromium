// Command check connects to the Chromium container over CDP, loads a page,
// prints its title, URL and HTML size, then saves a screenshot.
//
// The container must be running first (make compose-up).
//
//	go run ./check -addr http://localhost:9222 https://www.wikipedia.org
//	go run ./check -addr http://localhost:9222 -output wikipedia.png https://example.com
//	go run ./check -addr http://localhost:9222 -proxy socks5://host.docker.internal:2443 https://pixelscan.net/bot-check
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/go-rod/rod/lib/proto"

	"github.com/yvv4git/browser-chromium/examples/internal/cdp"
)

func main() {
	addr := flag.String("addr", "http://localhost:9222", "CDP endpoint of the Chromium container")
	output := flag.String("output", "check.png", "screenshot output file")
	proxy := flag.String("proxy", "", "proxy URL (socks5://, socks5h:// or http://), empty = direct")
	flag.Parse()

	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	target := flag.Arg(0)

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

	page.MustWaitStable()

	info := page.MustInfo()
	fmt.Printf("title: %s\n", info.Title)
	fmt.Printf("url:   %s\n", info.URL)

	html, err := page.HTML()
	if err != nil {
		log.Fatalf("html: %v", err)
	}
	fmt.Printf("html:  %d bytes\n", len(html))

	page.MustScreenshot(*output)
	fmt.Printf("screenshot saved: %s\n", *output)
}
