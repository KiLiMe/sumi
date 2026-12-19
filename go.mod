module sumi

go 1.27.3

require (
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/vivaui/viva v0.7.2-0.20261219014726-e46c6ecf8dc7
	golang.org/x/text v0.44.0
)

require (
	github.com/Microsoft/go-winio v0.6.4 // indirect
	github.com/dsnet/compress v0.0.0-20171208185109-cc9eb1d7ad76 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/gabstv/go-bsdiff v1.0.5 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

tool github.com/vivaui/viva/cmd/viva

replace github.com/vivaui/viva => github.com/KiLiMe/viva v0.0.0-20261219042541-bd2abd56cf82
