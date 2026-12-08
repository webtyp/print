//go:build !wasm

package print

// printPDF outside the browser is a no-op after validation.
func printPDF([]byte) error { return nil }

// printHTML outside the browser is a no-op after validation.
func printHTML([]byte) error { return nil }

// printImage outside the browser is a no-op after validation.
func printImage(string) error { return nil }
