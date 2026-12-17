package buildassets

import "webtyp.com/js"

// RenderJS declares that print shows in-memory blob: files and pictures in a hidden frame, so sitec enables
// frame-src/img-src/media-src blob: in the app's csp.json for apps that print.
func RenderJS() []*js.Script {
	return []*js.Script{{BlobMedia: true}}
}
