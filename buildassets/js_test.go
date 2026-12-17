package buildassets_test

import (
	"testing"

	"webtyp.com/print/buildassets"
)

func TestRenderJS_DeclaresBlobMedia(t *testing.T) {
	scripts := buildassets.RenderJS()
	if len(scripts) != 1 || !scripts[0].BlobMedia || scripts[0].Content != "" {
		t.Fatalf("RenderJS() = %+v, want single BlobMedia capability script with empty Content", scripts)
	}
}
