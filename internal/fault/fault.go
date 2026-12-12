// Package fault gives each failure the editor knows a code. What the user
// reads stays one line — the code and what it means — and how to check and
// fix it lives in docs/故障排查.md under the same code.
package fault

// Code is the tag a known failure carries: the hundreds digit says where it
// happens (E2 reading the settings, E3 while the window runs).
type Code string

const (
	WindowStart Code = "E101" // the window could not start

	NoSettings    Code = "E201" // the settings file could not be read
	BadSettings   Code = "E202" // the settings file is not settings
	SettingsWrite Code = "E203" // the settings file could not be written

	OpenFile Code = "E301" // a file could not be read
	SaveFile Code = "E302" // a file could not be written
	ReadDir  Code = "E303" // a folder could not be read

	OpenSession Code = "E304" // a session file could not be read
	SaveSession Code = "E305" // a session file could not be written
	BadSession  Code = "E306" // a file is not a session of a known version
	OpenURL     Code = "E307" // a link could not be opened

	DraftWrite Code = "E308" // a recovery copy of unsaved text could not be written
	DraftRead  Code = "E309" // the recovery copies could not be read
	BackupFile Code = "E310" // a file could not be backed up before a save
)

// Meanings are the one-line meanings of the codes, in the language of the
// source catalog: the log and the tests read them, the window says the
// localized line.
var Meanings = map[Code]string{
	WindowStart: "the window could not start",

	NoSettings:    "the settings file could not be read",
	BadSettings:   "the settings file is not settings",
	SettingsWrite: "the settings file could not be written",
	OpenFile:      "a file could not be read",
	SaveFile:      "a file could not be written",
	ReadDir:       "a folder could not be read",
	OpenSession:   "a session file could not be read",
	SaveSession:   "a session file could not be written",
	BadSession:    "a file is not a session of a known version",
	OpenURL:       "a link could not be opened",
	DraftWrite:    "a recovery copy of unsaved text could not be written",
	DraftRead:     "the recovery copies could not be read",
	BackupFile:    "a file could not be backed up before a save",
}

// Short is what the code means, in one line.
func (c Code) Short() string { return Meanings[c] }

// Line is a failure as the log prints it: the code, what it means, and the
// detail that tells this one from another.
func Line(c Code, detail string) string {
	s := string(c) + " " + c.Short()
	if detail != "" {
		s += " (" + detail + ")"
	}
	return s + ", see docs/故障排查.md"
}
