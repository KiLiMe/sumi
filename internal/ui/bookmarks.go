package ui

func (s *EditorSurface) BookmarkAt(x, y float32) (int, bool) {
	layout := &s.gutter
	lane := &layout.bookmark
	if x < lane.left || x >= lane.right {
		return 0, false
	}
	return layout.lineAt(y)
}
