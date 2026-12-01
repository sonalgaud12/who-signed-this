package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
)

// The only two lines that differ between the broken and the fixed build.
const (
	background = "#E05845"
	headline   = "✗  CHECKOUT IS DOWN"
)

// buildID is stamped in by ko via ldflags (see .ko.yaml); a BUILD_ID env var overrides it.
var buildID string

func main() {
	if v := os.Getenv("BUILD_ID"); v != "" {
		buildID = v
	}
	if buildID == "" {
		buildID = "unknown"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, page, background, html.EscapeString(headline), html.EscapeString(buildID))
	})
	fmt.Println("listening on :8080")
	_ = http.ListenAndServe(":8080", nil)
}

// No external assets: inline CSS, system fonts, empty favicon.
const page = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<link rel="icon" href="data:,">
<title>checkout</title>
<style>
  html, body { margin: 0; height: 100vh; }
  body {
    background: %s;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
    color: #fff;
  }
  h1 { font-size: 96px; font-weight: 700; margin: 0; white-space: pre; }
  p  { font-size: 28px; margin: 24px 0 0; opacity: 0.7; }
</style>
</head>
<body>
  <h1>%s</h1>
  <p>built by %s</p>
</body>
</html>
`
