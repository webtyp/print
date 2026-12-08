//go:build !wasm

package print_test

import (
	"testing"

	"webtyp.com/print"
)

func TestPDFValidation(t *testing.T) {
	if err := print.PDF(nil); err == nil {
		t.Fatal("expected error for empty PDF")
	}
	if err := print.PDF([]byte("<html>not a pdf</html>")); err == nil {
		t.Fatal("expected error for non-PDF payload")
	}
	if err := print.PDF([]byte("%PDF-1.4\n%%EOF\n")); err != nil {
		t.Fatalf("valid PDF rejected: %v", err)
	}
}

func TestImageValidation(t *testing.T) {
	invalid := []string{"", "   ", "javascript:alert(1)", "data:text/html,<script>", "//evil.example/a.png"}
	for _, u := range invalid {
		if err := print.Image(u); err == nil {
			t.Errorf("expected error for invalid image URL %q", u)
		}
	}
	valid := []string{"/files/1.jpg", "https://clinic.example/p.png", "blob:https://clinic.example/abc", "data:image/jpeg;base64,AA=="}
	for _, u := range valid {
		if err := print.Image(u); err != nil {
			t.Errorf("valid image URL %q rejected: %v", u, err)
		}
	}
}

func TestCapabilityDeclaresBlobMedia(t *testing.T) {
	scripts := (&print.Capability{}).RenderJS()
	if len(scripts) != 1 || !scripts[0].BlobMedia || scripts[0].Content != "" {
		t.Fatalf("RenderJS() = %+v, want single BlobMedia capability script with empty Content", scripts)
	}
}

func TestHTMLValidation(t *testing.T) {
	if err := print.HTML(nil); err == nil {
		t.Fatal("expected error for empty HTML")
	}
	if err := print.HTML([]byte("   \n\t ")); err == nil {
		t.Fatal("expected error for whitespace-only HTML")
	}
	if err := print.HTML([]byte("<!doctype html><html><body>ok</body></html>")); err != nil {
		t.Fatalf("valid HTML rejected: %v", err)
	}
}
