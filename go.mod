module dinky

go 1.26.0

require (
	github.com/gdamore/tcell/v3 v3.6.0
	github.com/google/renameio/v2 v2.0.0
	github.com/google/uuid v1.6.0
	github.com/mattn/go-runewidth v0.0.19
	github.com/rivo/tview v0.42.1-0.20260302132726-2a2df46fea4e
	github.com/rivo/uniseg v0.4.7
	github.com/sedwards2009/smidgen v0.0.0-20260512194805-3853ae73a7f9
)

require github.com/clipperhouse/displaywidth v0.11.0 // indirect

replace github.com/sedwards2009/smidgen => github.com/TechnoSparks/smidgen v0.2.0-tcell-v3.1

require (
	github.com/atotto/clipboard v0.1.4 // indirect
	github.com/blang/semver v3.5.1+incompatible
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/gdamore/encoding v1.0.1 // indirect
	github.com/lucasb-eyer/go-colorful v1.4.1 // indirect
	github.com/sergi/go-diff v1.4.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/term v0.46.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
)

replace github.com/rivo/tview => github.com/TechnoSparks/tview v0.42.2-tcell-v3.1
