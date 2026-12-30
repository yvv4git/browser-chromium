# check

Connects to the Chromium container over CDP, opens a page and demonstrates the
basic interactions:

- prints the page title and URL
- prints the size of the page HTML
- saves a screenshot to `output/check.png` next to the example source
- saves the page HTML to `output/page.html`
- masks `navigator.webdriver` and `navigator.plugins` by default (`-stealth=false` to disable)

## Usage

The container must be running first:

```bash
cd .. && make compose-up
```

Run the example:

```bash
go run ./check -addr http://localhost:9222 https://www.wikipedia.org
```

With a custom screenshot path:

```bash
go run ./check -addr http://localhost:9222 -output wikipedia.png https://example.com
```

Through a SOCKS5 proxy:

```bash
go run ./check -addr http://localhost:9222 -proxy socks5://host.docker.internal:1080 https://example.com
```

The screenshot captures the full page by default. Scroll to the bottom first to
trigger lazy-loaded content:

```bash
go run ./check -addr http://localhost:9222 -scroll https://www.wikipedia.org
```

## Flags

| Flag       | Default                 | Description                            |
| ---------- | ----------------------- | -------------------------------------- |
| `-addr`    | `http://localhost:9222` | CDP endpoint of the Chromium container |
| `-output`  | `check.png`             | Screenshot file inside `output/`       |
| `-proxy`   | empty                   | Proxy URL: `socks5://host:1080`        |
| `-scroll`  | `false`                 | Scroll to bottom before screenshot     |
| `-full`    | `true`                  | Capture full page (`false` = viewport) |
| `-wait`    | `10`                    | Seconds to wait after page load        |
| `-stealth` | `true`                  | Mask webdriver and plugins             |

Run `go run ./check -h` for the full list.
