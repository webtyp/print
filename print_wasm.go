//go:build wasm

package print

import "syscall/js"

const (
	pdfMIME           = "application/pdf"
	htmlMIME          = "text/html;charset=utf-8"
	cleanupFallbackMs = 60000
)

func printPDF(data []byte) error {
	return printBlob(data, pdfMIME)
}

func printHTML(data []byte) error {
	return printBlob(data, htmlMIME)
}

func printBlob(data []byte, mime string) error {
	arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(arr, data)

	parts := js.Global().Get("Array").New(1)
	parts.SetIndex(0, arr)
	opts := js.Global().Get("Object").New()
	opts.Set("type", mime)

	blob := js.Global().Get("Blob").New(parts, opts)
	urlObj := js.Global().Get("URL")
	blobURL := urlObj.Call("createObjectURL", blob).String()

	iframe := createHiddenFrame()
	cleaned := false
	var onLoad, onAfter, onFallback js.Func
	cleanup := func() {
		if cleaned {
			return
		}
		cleaned = true
		if parent := iframe.Get("parentNode"); parent.Truthy() {
			parent.Call("removeChild", iframe)
		}
		urlObj.Call("revokeObjectURL", blobURL)
		onLoad.Release()
		onAfter.Release()
		onFallback.Release()
	}

	onAfter = js.FuncOf(func(js.Value, []js.Value) any {
		cleanup()
		return nil
	})
	onFallback = js.FuncOf(func(js.Value, []js.Value) any {
		cleanup()
		return nil
	})
	onLoad = js.FuncOf(func(js.Value, []js.Value) any {
		win := iframe.Get("contentWindow")
		if win.Truthy() {
			win.Call("addEventListener", "afterprint", onAfter)
			win.Call("focus")
			win.Call("print")
		}
		js.Global().Call("setTimeout", onFallback, cleanupFallbackMs)
		return nil
	})

	iframe.Call("addEventListener", "load", onLoad)
	iframe.Set("src", blobURL)
	js.Global().Get("document").Get("body").Call("appendChild", iframe)
	return nil
}

func printImage(url string) error {
	iframe := createHiddenFrame()
	cleaned := false
	var onLoad, onImgLoad, onImgError, onAfter, onFallback js.Func
	cleanup := func() {
		if cleaned {
			return
		}
		cleaned = true
		if parent := iframe.Get("parentNode"); parent.Truthy() {
			parent.Call("removeChild", iframe)
		}
		onLoad.Release()
		onImgLoad.Release()
		onImgError.Release()
		onAfter.Release()
		onFallback.Release()
	}

	onAfter = js.FuncOf(func(js.Value, []js.Value) any {
		cleanup()
		return nil
	})
	onFallback = js.FuncOf(func(js.Value, []js.Value) any {
		cleanup()
		return nil
	})
	onImgError = js.FuncOf(func(js.Value, []js.Value) any {
		cleanup()
		return nil
	})
	onImgLoad = js.FuncOf(func(js.Value, []js.Value) any {
		win := iframe.Get("contentWindow")
		if win.Truthy() {
			win.Call("addEventListener", "afterprint", onAfter)
			win.Call("focus")
			win.Call("print")
		}
		js.Global().Call("setTimeout", onFallback, cleanupFallbackMs)
		return nil
	})
	onLoad = js.FuncOf(func(js.Value, []js.Value) any {
		doc := iframe.Get("contentDocument")
		if !doc.Truthy() {
			cleanup()
			return nil
		}
		body := doc.Get("body")
		body.Get("style").Call("setProperty", "margin", "0")
		img := doc.Call("createElement", "img")
		img.Get("style").Call("setProperty", "max-width", "100%")
		img.Get("style").Call("setProperty", "height", "auto")
		img.Get("style").Call("setProperty", "display", "block")
		img.Call("addEventListener", "load", onImgLoad)
		img.Call("addEventListener", "error", onImgError)
		img.Set("src", url)
		body.Call("appendChild", img)
		return nil
	})

	iframe.Call("addEventListener", "load", onLoad)
	iframe.Set("src", "about:blank")
	js.Global().Get("document").Get("body").Call("appendChild", iframe)
	return nil
}

func createHiddenFrame() js.Value {
	doc := js.Global().Get("document")
	iframe := doc.Call("createElement", "iframe")
	st := iframe.Get("style")
	st.Call("setProperty", "position", "fixed")
	st.Call("setProperty", "width", "0")
	st.Call("setProperty", "height", "0")
	st.Call("setProperty", "border", "0")
	st.Call("setProperty", "visibility", "hidden")
	iframe.Call("setAttribute", "aria-hidden", "true")
	return iframe
}
