// Package print sends PDFs and images straight to the browser's print dialog
// (or straight to the default printer when Chrome/Edge runs with --kiosk-printing
// or Edge's SilentPrintingEnabled policy).
//
//	if err := print.PDF(reportBytes); err != nil {
//		// invalid or empty PDF
//	}
//	if err := print.Image(photoURL); err != nil {
//		// empty or unsafe image URL
//	}
package print

import (
	"strings"

	"webtyp.com/dom"
	"webtyp.com/fmt"
)

const (
	pdfHeader = "%PDF-"
	pdfMIME   = "application/pdf"
)

// PDF prints a PDF document from its raw bytes. It validates the %PDF- header
// before handing it to the browser, so untrusted non-PDF payloads are never framed.
func PDF(data []byte) error {
	if err := validatePDF(data); err != nil {
		return err
	}
	dom.PrintFile(data, pdfMIME)
	return nil
}

// Image prints a single image from its URL (relative path, http/https, blob:,
// or data:image/).
func Image(url string) error {
	clean, err := validateImageURL(url)
	if err != nil {
		return err
	}
	dom.PrintImage(clean)
	return nil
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
