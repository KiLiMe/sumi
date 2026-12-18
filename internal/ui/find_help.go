package ui

import (
	"strings"

	"github.com/vivaui/viva/ui"

	"sumi/internal/i18n"
)

func searchHelpButton(f *FindState, topic string) {
	label := i18n.T(topic)
	button := ui.Button(label).Ghost().IconOnly().Pad(0).Width(26).Height(20).MinHeight(0).Shrink(0).Tooltip(label).Children(func() {
		ui.Text("(?)").FontSize(13).Color(ui.PageTheme().Primary)
	})
	if button.Clicked() {
		f.Help = topic
	}
}

// Keep help in the tool window so it cannot cover the editor or lose the
// selected match. A tab separates a syntax example from its explanation.
func searchHelpPage(f *FindState) {
	t := ui.PageTheme()
	topic := f.Help
	ui.Key(topic)
	ui.Column().Fill().Background(t.Background).Pad(12).Gap(8).Children(func() {
		ui.Row().FillWidth().Items(ui.Center).Children(func() {
			ui.Text(i18n.T(topic)).Grow(1).Bold()
			back := ui.Button(i18n.T("helpBack")).Outline().Small().AutoFocus()
			if back.Clicked() || ui.Shortcut(0, "escape") {
				f.FocusReplacement = f.Help == "helpReplacement"
				f.FocusQuery = !f.FocusReplacement
				f.Help = ""
			}
		})
		ui.Scroll().Grow(1).FillWidth().Scrollbars().Children(func() {
			ui.Column().FillWidth().PadRight(10).Gap(7).Children(func() {
				for line := range strings.SplitSeq(i18n.T(topic+"Text"), "\n") {
					example, description, pair := strings.Cut(line, "\t")
					if !pair {
						ui.Wrap(line).FillWidth().FontSize(13).Color(t.MutedForeground)
						continue
					}
					ui.Row().FillWidth().Gap(8).Children(func() {
						ui.Text(example).Mono().Width(110).FontSize(13).Color(t.Primary)
						ui.Wrap(description).Grow(1).FontSize(13)
					})
				}
			})
		})
	})
}
