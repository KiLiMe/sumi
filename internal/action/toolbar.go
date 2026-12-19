package action

import "strings"

const ToolbarSeparator = "|"

func ToolbarClassic() []string {
	return strings.Fields(`favoriteFiles openFolder | newFile newWindow openFile | saveFile saveFileAs saveCopy | undo redo | cut copy paste delete | find replace | toggleWrap | toggleFold | zoomIn zoomOut | language customizeSyntax | quit`)
}

func ToolbarStandard() []string {
	return strings.Fields(`toggleSide | newFile openFile saveFile saveFileAs saveAllFiles | undo redo | cut copy paste | find replace | toggleWrap toggleFold | zoomIn zoomOut | language | favoriteFiles openFolder`)
}

func ToolbarCompact() []string {
	return strings.Fields(`toggleSide | newFile openFile saveFile saveAllFiles | undo redo | find replace | toggleWrap`)
}

func ToolbarCandidates() []string {
	ids := make([]string, len(All))
	for i, a := range All {
		ids[i] = a.ID
	}
	return ids
}
