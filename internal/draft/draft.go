// Package draft keeps the index of the recovery copies: which tab each copy
// belongs to, and what a save of that tab would write (see ADR-024). It is a
// pure package, like internal/store: the copies and the folder they live in are
// bytes and paths, which internal/sys reads and writes.
package draft

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"sumi/internal/session"
)

// Version is the format of the index this package writes.
const Version = 1

// Entry is one recovery copy as the index holds it. The copy itself is a file
// named ID in the folder of the copies, holding the bytes a save would write.
type Entry struct {
	// Untitled tabs are absent from the file session. One-based positions
	// leave zero available for copies from earlier releases.
	Position int `json:"position,omitempty"`
	// ID names the copy's file. For a tab with a file it is IDFor(path), so
	// that one file has one copy however often the window starts.
	ID string `json:"id"`
	// Path is the file the tab edits, "" for a tab that was never saved.
	Path string `json:"path,omitempty"`
	// Encoding and Ending are how a save would write the copy, which is
	// already written so: a reader of the copy needs neither, and the tab that
	// gets the text back needs both.
	Encoding string `json:"encoding,omitempty"`
	UTF8Body bool   `json:"utf8Body,omitempty"`
	Ending   string `json:"ending,omitempty"`
	// Language is the scheme the tab was read with, when the user picked one:
	// it cannot be found again from a file that does not say it.
	Language string `json:"language,omitempty"`
	// Size and Written are the stamp of the file when the copy was made. A
	// file that moved since is one the window asks about before writing over
	// it (ADR-010).
	Size    int64 `json:"size,omitempty"`
	Written int64 `json:"written,omitempty"`
	// SavedAt is when the copy was written, in Unix nanoseconds: the copies
	// come back in the order they were made.
	SavedAt int64         `json:"savedAt,omitempty"`
	Caret   int           `json:"caret,omitempty"`
	View    *session.View `json:"view,omitempty"`
	Active  bool          `json:"active,omitempty"`
}

// Index is what the index file holds: a version, and the entries of the copies
// that are on disk.
type Index struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// Parse reads the index. A file that is not JSON, or is of a version this
// package does not know, is an error: the copies stay on disk for a person to
// recover, and the window starts with none rather than with a guess.
func Parse(data []byte) (Index, error) {
	var ix Index
	if err := json.Unmarshal(data, &ix); err != nil {
		return Index{}, err
	}
	if ix.Version < 1 || ix.Version > Version {
		return Index{}, fmt.Errorf("draft index version %d, want %d", ix.Version, Version)
	}
	return ix.Clean(), nil
}

// Marshal writes the index as the file holds it.
func Marshal(ix Index) ([]byte, error) {
	b, err := json.MarshalIndent(ix.Clean(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Clean drops what an index cannot hold: an entry with no id names no file, and
// a repeated id is one copy, the later entry being the one on disk.
func (ix Index) Clean() Index {
	ix.Version = Version
	out := make([]Entry, 0, len(ix.Entries))
	at := make(map[string]int, len(ix.Entries))
	for _, e := range ix.Entries {
		if e.ID == "" {
			continue
		}
		if i, ok := at[e.ID]; ok {
			out[i] = e
			continue
		}
		at[e.ID] = len(out)
		out = append(out, e)
	}
	ix.Entries = out
	return ix
}

// Find is the entry of id, if the index holds it.
func (ix Index) Find(id string) (Entry, bool) {
	for _, e := range ix.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// ByPath is the entry of the copy of a file, if the window was holding one.
func (ix Index) ByPath(path string) (Entry, bool) {
	if path == "" {
		return Entry{}, false
	}
	for _, e := range ix.Entries {
		if e.Path == path {
			return e, true
		}
	}
	return Entry{}, false
}

// Put keeps e in the index, in place of the entry of its id, and says whether
// the index grew: a copy written again is the same copy.
func (ix *Index) Put(e Entry) {
	for i := range ix.Entries {
		if ix.Entries[i].ID == e.ID {
			ix.Entries[i] = e
			return
		}
	}
	ix.Entries = append(ix.Entries, e)
}

// Remove drops the entry of id, and says whether it was there.
func (ix *Index) Remove(id string) bool {
	for i, e := range ix.Entries {
		if e.ID == id {
			ix.Entries = append(ix.Entries[:i], ix.Entries[i+1:]...)
			return true
		}
	}
	return false
}

// IDFor is the id of the copy of a file: a hash of its path, so that one file
// has one copy across restarts, and two files of the same name in different
// folders do not share one.
func IDFor(path string) string {
	sum := sha256.Sum256([]byte(path))
	return "p-" + hex.EncodeToString(sum[:8])
}

// NewID is the id of the copy of a tab that has no file. Such a tab cannot be
// known again by a name it never had, so its copy is found by being the one no
// tab of the session took.
func NewID() string { return "u-" + strconv.FormatInt(time.Now().UnixNano(), 36) }
