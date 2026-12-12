package app

// SetLineEnding writes the tab in front with ending, CR+LF or LF. The text
// is kept with \n breaks and this is the one way the file spells them, so
// the file on disk still has the ending it was read with until the user
// saves: that is a change to make, not one to hide.
func (a *App) SetLineEnding(ending string) {
	t := a.current()
	if t == nil || t.loading || t.st.ReadOnly || t.ending == ending {
		return
	}
	t.ending = ending
	a.refresh()
}
