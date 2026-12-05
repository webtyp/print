//go:build !wasm

package print

import "webtyp.com/js"

// Capability declares this package's CSP requirement to sitec so any app that
// imports webtyp/print receives frame-src/img-src/media-src blob: automatically.
type Capability struct{}

// RenderJS is the sitec producer (zero-value safe on &Capability{}) that declares
// BlobMedia without emitting any JavaScript file.
func (*Capability) RenderJS() []*js.Script {
	return []*js.Script{{BlobMedia: true}}
}
