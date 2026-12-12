module sumi

go 1.27.3

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/egoist/mygo v0.8.3
	golang.org/x/text v0.43.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

// Our fork of mygo, the same one wt-go builds on: the editor's line endings,
// the clipboard and the console patches this app uses come from it, so the
// library and `go tool mygo` come from the same place (see docs/decisions.md).
// The branch is the fork's `my-go-custom-gtk3` (a second name for
// `my-go-custom`, both at the same commit): the same patches, on top of
// upstream mygo v0.11.1, whose GTK 3 backend this app draws with.
replace github.com/egoist/mygo => github.com/KiLiMe/mygo v0.9.1-0.20261204082120-680cb128acef
