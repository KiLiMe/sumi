package app

import (
	"os"
	"testing"

	"github.com/vivaui/viva/gfx"

	"sumi/internal/codec"
	"sumi/internal/i18n"
)

func TestEncodingConvert(t *testing.T) {
	a, main, path := openText(t, "中文")
	tab := a.current()
	clickButton(t, main, "UTF-8")
	if a.encodingDialog == nil {
		t.Fatal("status")
	}
	d := toolDriver(t, a, a.encodingPage, 310, 300)
	d.Type("936")
	d.Paint()
	d.Key(gfx.KeyEnter, 0)
	d.Paint()
	if a.encodingDialog != nil || !tab.modified() || tab.enc != codec.GBK || tab.doc.String() != "中文" || configBytes(t, path) != "中文" {
		t.Fatal(tab.enc, a.message)
	}
	a.SetEncoding(codec.UTF8)
	if tab.modified() {
		t.Fatal("return to saved encoding")
	}
	a.SetEncoding(codec.GBK)
	a.SaveFile()
	if configBytes(t, path) != "\xd6\xd0\xce\xc4" || tab.modified() {
		t.Fatal(a.message)
	}
	tab.doc.Insert("😀")
	if a.writeTab(tab, path) || !tab.modified() || configBytes(t, path) != "\xd6\xd0\xce\xc4" {
		t.Fatal("lossy save")
	}
	if !a.keepDraftsForExit(a.tabs) {
		t.Fatal(a.message)
	}
	b := newApp()
	b.NewFile()
	b.loadDrafts()
	if b.restoreDrafts() != 1 || b.current().doc.String() != tab.doc.String() || b.current().enc != codec.GBK {
		t.Fatal("draft loss")
	}
}

func TestReopenEncoding(t *testing.T) {
	a, main, path := openText(t, "caf\xe9")
	tab := a.current()
	tab.doc.Insert("unsaved")
	before := tab.doc.String()
	main.Paint()
	for _, key := range []string{"formatMenu", "encoding"} {
		r, ok := findHit(main, i18n.T(key))
		if !ok {
			t.Fatal(key)
		}
		main.Click(r.X+r.Width/2, r.Y+r.Height/2)
		main.Paint()
	}
	choose := func(q string) {
		d := toolDriver(t, a, a.encodingPage, 340, 440)
		d.Type(q)
		d.Paint()
		r, ok := findHit(d, i18n.T("encodingReopen"))
		if !ok {
			t.Fatal("radio")
		}
		d.Click(r.X+r.Width/2, r.Y+r.Height/2)
		d.Paint()
		if !a.encodingDialog.Reopen {
			t.Fatal("reopen")
		}
		clickButton(t, d, i18n.T("ok"))
		if !a.dialog.active {
			t.Fatal("missing confirmation")
		}
	}
	choose("1252")
	a.answerDialog(1)
	if tab.doc.String() != before {
		t.Fatal("cancel")
	}
	a.openEncoding()
	choose("utf8")
	a.answerDialog(0)
	if tab.doc.String() != before || !tab.modified() {
		t.Fatal("invalid input lost edits")
	}
	a.openEncoding()
	choose("1252")
	a.answerDialog(0)
	if tab.doc.String() != "café" || tab.modified() || tab.enc != "Windows-1252" || configBytes(t, path) != "caf\xe9" {
		t.Fatal(tab.doc.String(), tab.enc, a.message)
	}
	files, active := a.sessionFiles()
	session := path + ".sumisession"
	if err := a.writeSession(session, files, active); err != nil {
		t.Fatal(err)
	}
	b := newApp()
	b.loadSession(session, true)
	if b.current().doc.String() != "café" || b.current().modified() {
		t.Fatal("session decode")
	}
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if !a.reload(tab) || tab.enc != "Windows-1252" {
		t.Fatal("reload")
	}
}

func TestEncodingRefusesLoss(t *testing.T) {
	a, _, _ := openText(t, "😀")
	a.SetEncoding(codec.GBK)
	if a.current().enc != codec.UTF8 || a.current().modified() || a.message == "" {
		t.Fatal("accepted lossy conversion")
	}
}
