package sys

import (
	"os"
	"path/filepath"
	"testing"

	"sumi/internal/codec"
)

func TestCopyRejectsLateReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "copy")
	if err := os.WriteFile(path, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := WriteTextCopy(path, "copy", codec.UTF8, nil); err == nil {
		t.Fatal("overwrote unexpected file")
	}
	info, err := CopyDestination(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := WriteTextCopy(path, "copy", codec.UTF8, info); err == nil {
		t.Fatal("overwrote changed file")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "changed" {
		t.Fatal(err, string(data))
	}
	if os.Symlink(path, path+".link") == nil {
		if _, err := CopyDestination(path + ".link"); err == nil {
			t.Fatal("accepted link")
		}
	}
}
