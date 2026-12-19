package sys

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPrintPreview(t *testing.T) {
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}}
	err := printPreview("</title>", "\n中文 <script>alert(1)</script>&", func(url string) error {
		resp, err := client.Get(url + "wrong")
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != 404 {
			t.Fatal(resp.Status)
		}
		resp, err = client.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		for _, part := range []string{"&lt;/title&gt;", "\n中文 &lt;script&gt;alert(1)&lt;/script&gt;&amp;", "window.print()"} {
			if !strings.Contains(string(body), part) {
				t.Fatalf("missing %q in %s", part, body)
			}
		}
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal(resp.Header)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	denied := errors.New("no browser")
	if err := printPreview("", "", func(string) error { return denied }); !errors.Is(err, denied) {
		t.Fatal(err)
	}
}
