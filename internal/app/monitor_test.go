package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/text"

	"sumi/internal/codec"
	"sumi/internal/sys"
)

func monitorFixture(t *testing.T) (*App, *tab, func(string)) {
	t.Helper()
	a := testApp(t)
	path := filepath.Join(t.TempDir(), "events.log")
	write := func(value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("old")
	a.open(path)
	t.Cleanup(a.stopMonitor)
	return a, a.current(), write
}

func TestMonitorModes(t *testing.T) {
	a, tab, write := monitorFixture(t)
	write("first update")
	a.pollMonitors()
	if tab.doc.String() != "old" || a.dialog.active {
		t.Fatal("poll touched unmonitored tab")
	}
	a.Do("toggleMonitor")
	a.pollMonitors()
	if !a.dialog.active || tab.doc.String() != "old" {
		t.Fatal("monitor did not ask")
	}
	a.answerDialog(1)
	a.Do("toggleAutoReload")
	tab.doc.SetSelection(text.Range{Start: 1, End: 2})
	write("second update")
	a.pollMonitors()
	if tab.doc.String() != "second update" || tab.doc.Selection() != (text.Range{Start: 1, End: 2}) {
		t.Fatal("lost reading position")
	}
	a.Do("toggleFollow")
	if tab.doc.Caret() != tab.doc.RuneCount() {
		t.Fatal("did not jump to end")
	}
	write("日志\n")
	a.CheckDisk()
	if tab.doc.Caret() != 3 || tab.doc.String() != "日志\n" {
		t.Fatal("follow did not track truncated log")
	}
	a.Do("toggleAutoReload")
	if tab.follow || tab.autoReload || !tab.monitor {
		t.Fatal("wrong dependencies")
	}
}

func TestMonitorRecreatedAndDirty(t *testing.T) {
	a, tab, write := monitorFixture(t)
	a.toggleFollow()
	stamp := time.Unix(0, tab.stamp.Written)
	if err := os.Remove(tab.path); err != nil {
		t.Fatal(err)
	}
	a.pollMonitors()
	if !tab.missing || tab.doc.String() != "old" {
		t.Fatal("missing file lost buffer")
	}
	write("new")
	if err := os.Chtimes(tab.path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	a.pollMonitors()
	if tab.missing || tab.doc.String() != "new" {
		t.Fatal("missed replacement")
	}
	tab.doc.Insert("!")
	write("external")
	a.pollMonitors()
	if !a.dialog.active || tab.doc.String() != "new!" {
		t.Fatal("dirty follow did not ask")
	}
	a.answerDialog(0)
	a.pollMonitors()
	if a.dialog.active || tab.doc.String() != "new!" {
		t.Fatal("ignored keep answer")
	}
}

func TestMonitorPendingRead(t *testing.T) {
	a, tab, write := monitorFixture(t)
	a.toggleFollow()
	a.reading = true
	write(strings.Repeat("x", loadLimit+1))
	a.pollMonitors()
	a.CheckDisk()
	if len(a.pending) != 1 || !tab.reloading || !a.pending[0].automatic {
		t.Fatal("expected one queued read")
	}
	r := a.pending[0]
	a.pending = nil
	tab.encDirty = true
	a.finishRead(r, codec.Decoded{Text: "stale"}, nil)
	if tab.reloading || tab.doc.String() != "old" || !tab.modified() {
		t.Fatal("overwrote encoding change")
	}
	a.pollMonitors()
	if !a.dialog.active {
		t.Fatal("lost conflict after cancelled read")
	}
}

func TestMonitorTimerLifetime(t *testing.T) {
	a, tab, _ := monitorFixture(t)
	a.delivery = &vapp.Delivery{}
	a.toggleFollow()
	timer := a.monitorTimer
	if timer == nil || !tab.autoReload || !tab.monitor {
		t.Fatal("follow did not start monitoring")
	}
	a.toggleFollow()
	if a.monitorTimer != timer || !tab.autoReload {
		t.Fatal("leaving follow restarted polling")
	}
	a.toggleMonitor()
	if a.monitorTimer != nil || tab.autoReload {
		t.Fatal("timer survived disable")
	}
	a.toggleFollow()
	a.removeTab(tab)
	if a.monitorTimer != nil || a.monitorSlot != nil {
		t.Fatal("timer survived last monitored tab")
	}
}

func TestMonitorStaleCompletion(t *testing.T) {
	for _, scenario := range []string{"edit", "disable", "close", "replace", "follow"} {
		t.Run(scenario, func(t *testing.T) {
			a, tab, write := monitorFixture(t)
			a.toggleFollow()
			write("new disk text")
			disk, err := sys.Stat(tab.path)
			if err != nil {
				t.Fatal(err)
			}
			tab.reloading = true
			r := pendingRead{tab: tab, path: tab.path, version: tab.doc.TrackEdits(), reload: true, automatic: true, original: tab.stamp, disk: disk, enc: tab.enc, ending: tab.ending}
			want := "old"
			switch scenario {
			case "edit":
				tab.doc.Insert("!")
				want = "old!"
			case "disable":
				a.toggleMonitor()
			case "close":
				a.removeTab(tab)
			case "replace":
				write("another disk version")
			case "follow":
				want = "new disk text"
			}
			a.finishRead(r, codec.Decoded{Text: "new disk text"}, nil)
			if tab.doc.String() != want || tab.doc.Caret() != tab.doc.RuneCount() {
				t.Fatalf("got %q at %d", tab.doc.String(), tab.doc.Caret())
			}
		})
	}
}
