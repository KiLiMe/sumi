package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopFileUsesManifestLocalesAndInstallPaths(t *testing.T) {
	dir := t.TempDir()
	manifest := `[app]
name = "sumi"
id = "com.sumi.desktop"
version = "0.2.2"
package = "."
executable = "sumi"

[[app.file_types]]
name = "Text Document"
extensions = ["txt"]
mime = "text/plain"

[linux]
comment = "English description"

[linux.locales.zh_CN]
comment = "中文描述"
`
	if err := os.WriteFile(filepath.Join(dir, "viva.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := desktopFile(dir, "/opt/sumi/sumi", "/usr/bin/env GDK_BACKEND=x11,wayland", "/opt/sumi/icon.png", "com.sumi.desktop")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"Name=sumi\n",
		"Comment=English description\n",
		"Comment[zh_CN]=中文描述\n",
		"Exec=/usr/bin/env GDK_BACKEND=x11,wayland /opt/sumi/sumi %F\n",
		"Icon=/opt/sumi/icon.png\n",
		"Categories=Utility;TextEditor;\n",
		"StartupWMClass=com.sumi.desktop\n",
		"MimeType=text/plain;\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("desktop file lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Name[zh_CN]") {
		t.Errorf("unset locale fields should be omitted:\n%s", text)
	}
}
