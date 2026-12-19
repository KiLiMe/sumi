package sys

import (
	"crypto/rand"
	"fmt"
	"html"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	vapp "github.com/vivaui/viva/app"
)

func PrintPreview(title, text string) error {
	return printPreview(title, text, vapp.OpenURL)
}

// A short-lived, single-use URL keeps unsaved text out of temporary files
// and command lines. Only the browser's interactive print dialog can print.
func printPreview(title, text string, open func(string) error) error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	host := listener.Addr().String()
	path := "/" + rand.Text()
	var served atomic.Bool
	server := &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: time.Minute}
	server.SetKeepAlivesEnabled(false)
	timer := time.AfterFunc(time.Minute, func() { _ = server.Close() })
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Host != host || r.URL.Path != path || served.Swap(true) {
			http.NotFound(w, r)
			return
		}
		defer listener.Close()
		defer timer.Stop()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'")
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>%s</title><style>body{font:11pt/1.45 monospace;white-space:pre-wrap;overflow-wrap:anywhere;tab-size:4}</style><body>%s<script>window.addEventListener('load',()=>window.print())</script></body>`, html.EscapeString(title), html.EscapeString(text))
	})
	go func() { _ = server.Serve(listener) }()
	if err := open("http://" + host + path); err != nil {
		timer.Stop()
		_ = server.Close()
		return err
	}
	return nil
}
