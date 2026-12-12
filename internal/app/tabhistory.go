package app

// Store recency on the document so dragging tabs cannot reorder history.
func (a *App) activate(index int) {
	if len(a.tabs) == 0 {
		a.active = -1
		return
	}
	a.active = index
	a.visit++
	a.tabs[index].lastVisit = a.visit
}

func (a *App) recentTab() {
	best := -1
	for i, t := range a.tabs {
		if i != a.active && (best < 0 || t.lastVisit > a.tabs[best].lastVisit) {
			best = i
		}
	}
	a.SelectTab(best)
}

// Keep paths only. Discarded edits and large buffers must not survive closing.
func (a *App) rememberClosed(t *tab) {
	a.forgetDraft(t)
	if t.path == "" || t.loading {
		return
	}
	const limit = 20
	if len(a.closedPaths) == limit {
		a.closedPaths = a.closedPaths[1:]
	}
	a.closedPaths = append(a.closedPaths, t.path)
}

func (a *App) reopenTab() {
	i := len(a.closedPaths) - 1
	path := a.closedPaths[i]
	a.closedPaths = a.closedPaths[:i]
	a.open(path)
	a.refresh()
}
