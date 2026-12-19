package store

import "encoding/json"

const MaxRecentFiles = 32

// Keep history private and independently removable. Runtime files are never
// used to override preferences from the user's TOML document.
type State struct {
	Favorites      []string       `json:"favorites,omitempty"`
	EncodingWindow WindowBounds   `json:"encodingWindow,omitzero"`
	EncodingUses   map[string]int `json:"encodingUses,omitempty"`
	SyntaxWindow   WindowBounds   `json:"syntaxWindow,omitzero"`
	SyntaxUses     map[string]int `json:"syntaxUses,omitempty"`
	SideWidth      float32        `json:"sideWidth"`
	FindWindow     WindowBounds   `json:"findWindow,omitzero"`
	FontWindow     WindowBounds   `json:"fontWindow,omitzero"`
}
type History struct {
	RecentFiles []string `json:"recentFiles,omitempty"`
	Find        []string `json:"find"`
	Replace     []string `json:"replace"`
}

func (s Settings) State() State {
	return State{Favorites: s.Favorites, EncodingWindow: s.EncodingWindow, EncodingUses: s.EncodingUses, SideWidth: s.SideWidth, FindWindow: s.FindWindow, FontWindow: s.SettingsWindow, SyntaxWindow: s.SyntaxWindow, SyntaxUses: s.SyntaxUses}
}
func (s Settings) History() History {
	return History{RecentFiles: s.RecentFiles, Find: s.SearchFindHistory, Replace: s.SearchReplaceHistory}
}
func (s *Settings) ReadState(data []byte) error {
	state := s.State()
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	s.Favorites = state.Favorites
	s.EncodingWindow, s.EncodingUses = state.EncodingWindow, state.EncodingUses
	s.SyntaxWindow, s.SyntaxUses = state.SyntaxWindow, state.SyntaxUses
	s.SideWidth = min(MaxSideWidth, max(MinSideWidth, state.SideWidth))
	s.FindWindow = state.FindWindow
	s.SettingsWindow = state.FontWindow
	return nil
}

func (s *Settings) ReadHistory(data []byte) error {
	var h History
	if err := json.Unmarshal(data, &h); err != nil {
		return err
	}
	s.RecentFiles = h.RecentFiles[:min(len(h.RecentFiles), MaxRecentFiles)]
	s.SearchFindHistory = cleanHistory(h.Find)
	s.SearchReplaceHistory = cleanHistory(h.Replace)
	return nil
}
