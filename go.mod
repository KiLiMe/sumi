module sumi

go 1.27.3

require (
	github.com/longbridgeapp/opencc v0.3.13
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/vivaui/viva v0.7.2-0.20261219014726-e46c6ecf8dc7
	golang.org/x/sys v0.50.0
	golang.org/x/text v0.44.0
)

require (
	github.com/Microsoft/go-winio v0.6.4 // indirect
	github.com/dsnet/compress v0.0.0-20171208185109-cc9eb1d7ad76 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/gabstv/go-bsdiff v1.0.5 // indirect
	github.com/liuzl/cedar-go v0.0.0-20170805034717-80a9c64b256d // indirect
	github.com/liuzl/da v0.0.0-20180704015230-14771aad5b1d // indirect
)

tool github.com/vivaui/viva/cmd/viva

replace github.com/vivaui/viva => github.com/KiLiMe/viva v0.0.0-20261221074537-b9d6bd037422
