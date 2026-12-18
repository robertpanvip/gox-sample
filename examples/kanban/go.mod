module github.com/robertpanvip/gox-kanban

go 1.27.2

require (
	github.com/gox-projects/gox-backend/rust/go v0.0.0
	github.com/robertpanvip/gox-core v0.6.10
)

require github.com/rivo/uniseg v0.4.7 // indirect

replace github.com/robertpanvip/gox-core => ../../../gox-core

replace github.com/gox-projects/gox-backend/rust/go => ../../../gox-backend/rust/go
