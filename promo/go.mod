module github.com/fdaio/tyd/promo

go 1.27.5

require (
	github.com/nsgo-dev/nsgo v0.6.1-nightly.20261211.0.20261212060149-ac8a5eac0848
	github.com/nsgo-dev/nsgo-stage/audio v0.0.0
	github.com/nsgo-dev/nsgo-stage/motion v0.0.0-20261218104219-9d1be9ffc34d
)

require (
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/makiuchi-d/gozxing v0.1.1 // indirect
	github.com/nsgo-dev/nsgo-media v0.1.1-0.20261130123330-114e180a60fa // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
)

// nsgo-stage is not tagged yet, so motion's requirement on the sibling
// audio module names v0.0.0; point it at the same pinned commit.
replace github.com/nsgo-dev/nsgo-stage/audio v0.0.0 => github.com/nsgo-dev/nsgo-stage/audio v0.0.0-20261218104219-9d1be9ffc34d
