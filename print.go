// Package print sends PDFs, HTML documents, and images straight to the browser's print dialog
// (or straight to the default printer when Chrome/Edge runs with --kiosk-printing
// or Edge's SilentPrintingEnabled policy).
//
//	if err := print.PDF(reportBytes); err != nil {
//		// invalid or empty PDF
//	}
//	if err := print.HTML(voucherHTML); err != nil {
//		// empty HTML
//	}
//	if err := print.Image(photoURL); err != nil {
//		// empty or unsafe image URL
//	}
package print

import (
	"bytes"
	"strings"

	"webtyp.com/fmt"
)

const pdfHeader = "%PDF-"

// PDF prints a PDF document from its raw bytes. It validates the %PDF- header
// before creating a same-origin application/pdf blob URL so untrusted non-PDF
// payloads are never framed.
func PDF(data []byte) error {
	if err := validatePDF(data); err != nil {
		return err
	}
	return printPDF(data)
}

// HTML prints a self-contained HTML document (which may carry @page rules for
// paper sizes such as 80 mm thermal rolls, Letter, or A4) via a hidden same-origin
// text/html blob URL iframe.
func HTML(data []byte) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return fmt.Err("document", "empty")
	}
	return printHTML(data)
}

// Image prints a single image from its URL (relative path, http/https, blob:,
// or data:image/).
func Image(url string) error {
	clean, err := validateImageURL(url)
	if err != nil {
		return err
	}
	return printImage(clean)
}

func validatePDF(data []byte) error {
	if len(data) < len(pdfHeader) {
		return fmt.Err("document", "empty")
	}
	for i := 0; i < len(pdfHeader); i++ {
		if data[i] != pdfHeader[i] {
			return fmt.Err("document", "format", "invalid")
		}
	}
	return nil
}

func validateImageURL(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", fmt.Err("image", "empty")
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") {
		return u, nil
	}
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "blob:") ||
		strings.HasPrefix(lower, "data:image/") {
		return u, nil
	}
	return "", fmt.Err("image", "address", "invalid")
}
