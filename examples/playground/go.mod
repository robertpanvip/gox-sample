module github.com/robertpanvip/gox-playground

go 1.27.2

require (
	github.com/robertpanvip/gox-core v0.0.0
	github.com/gox-projects/gox-backend/rust/android v0.0.0
	github.com/gox-projects/gox-backend/rust/go v0.0.0
	github.com/gox-projects/gox-backend/skia v0.0.0
	github.com/gox-projects/gox-backend/web v0.0.0
	golang.org/x/mobile v0.0.0-20261117202452-47699113848a
)

require (
	github.com/ahati/yoga-go-binding v0.1.0 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/richardwilkes/canvas v0.3.2 // indirect
	github.com/gox-projects/gox-backend/third_party/skia v0.0.0 // indirect
	golang.org/x/exp/shiny v0.0.0-20261113113407-e3970619a1a4 // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/robertpanvip/gox-core => ../../../gox-core

replace github.com/gox-projects/gox-backend/rust/go => ../../../gox-backend/rust/go

replace github.com/gox-projects/gox-backend/rust/android => ../../../gox-backend/rust/android

replace github.com/gox-projects/gox-backend/skia => ../../../gox-backend/skia

replace github.com/gox-projects/gox-backend/web => ../../../gox-backend/web

replace github.com/gox-projects/gox-backend/third_party/skia => ../../../gox-backend/third_party/skia

