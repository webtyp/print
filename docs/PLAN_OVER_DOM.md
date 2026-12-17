# PLAN — `print` sin etiquetas: valida y delega en `dom`

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina solo: cuando la verificación final pase, no preguntes nada; deja el resultado en tu archivo de trabajo.

Master: `webtyp/docs/CARD_SPLIT_PUBLISH_MASTER_PLAN.md` (D2, fase F1). Ejecución local, **sin publicar**. Plan 2 de 4: antes tiene que estar hecho `webtyp/dom/docs/PLAN_PRINT_PRIMITIVES.md`.

`docs/PLAN.md` de este repo («borrar `print.HTML`») es de otra ola y ya está aplicado en el árbol, sin commit (`print.go`, `print_wasm.go`, `print_nowasm.go`, `print_test.go`, `lang.json`). **No lo reviertas.** Trabaja encima y no borres ese `docs/PLAN.md`.

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Por qué
El gate `sides` de `gotest` falla en este repo:
```
js.go: //go:build !wasm; a wasm tag belongs only on a Web Worker's main.go: browser code goes to frontend/, server code to backend/, and what differs by platform is passed in by the main (BUILD_DESTINATIONS D34)
print_nowasm.go: //go:build !wasm; …
print_wasm.go: //go:build wasm; …
```
`print_wasm.go` usa `syscall/js`. Esa parte pasa a `dom` (plan 1: `dom.PrintFile`, `dom.PrintImage`), y `print` se queda solo con la validación. `js.go` es un productor de `sitec`, así que va a `buildassets/`. La API pública `print.PDF` y `print.Image` no cambia. No se crea `frontend/`: sin `syscall/js`, la raíz compila en los dos lados.

## APIs usadas
| Símbolo | Firma | Dónde |
|---|---|---|
| `dom.PrintFile` | `func PrintFile(data []byte, mime string)` | `webtyp/dom` local (plan 1) |
| `dom.PrintImage` | `func PrintImage(url string)` | `webtyp/dom` local (plan 1) |
| `js.Script` | `struct{ …; BlobMedia bool; Content string; … }` | `webtyp.com/js` v0.1.12 (ya en `go.mod`) |

Si una firma no coincide con esta tabla, detente y escribe el símbolo en tu archivo de trabajo. Nunca la adaptes adivinando.

## Etapa 1 — `dom` local
```bash
cd webtyp/print
go mod edit -replace webtyp.com/dom=../dom
go get webtyp.com/dom
go mod tidy
```
Nunca escribas líneas de `go.mod` o `go.sum` a mano. Si `go get` o `go mod tidy` falla, detente y anota el error.

## Etapa 2 — la raíz delega en `dom`
- **Borra** `print_wasm.go` y `print_nowasm.go`.
- En `print.go`:
  - agrega `"webtyp.com/dom"` a los imports;
  - agrega la constante `pdfMIME = "application/pdf"` junto a `pdfHeader`;
  - cambia el cuerpo de `PDF` e `Image` como sigue (el resto del archivo no cambia):
```go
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
```
Comprobar: `grep -rn "syscall/js\|printPDF\|printImage\|printBlob\|createHiddenFrame\|go:build" --include=*.go . | grep -v _test.go` no da resultados. Commit.

## Etapa 3 — productor de `sitec` a `buildassets/`
- **Borra** `js.go`, con el tipo `Capability`.
- Archivo nuevo `buildassets/js.go`, igual que `webtyp/layout/crudview/buildassets/js.go`:
```go
package buildassets

import "webtyp.com/js"

// RenderJS declares that print shows in-memory blob: files and pictures in a hidden frame, so sitec enables
// frame-src/img-src/media-src blob: in the app's csp.json for apps that print.
func RenderJS() []*js.Script {
	return []*js.Script{{BlobMedia: true}}
}
```
- En `print_test.go`, borra `TestCapabilityDeclaresBlobMedia`. Crea `buildassets/js_test.go`:
```go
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
```
- Nadie más usa `print.Capability`: `grep -rn "print.Capability" ~/Dev/Project/webtyp ~/Dev/Project/veltylabs --include=*.go` no da resultados.
- Comprobar: `grep -rn "Capability" --include=*.go .` no da resultados. Commit.

## Etapa 4 — documentación
En `README.md`, cambia la sección `## CSP` por:
```markdown
## CSP

`print/buildassets` declares `js.Script{BlobMedia: true}` to `sitec`, which enables `frame-src`/`img-src`/`media-src
blob:` in `csp.json` for apps that print, while other apps stay locked down. The browser work (hidden frame, print
dialog, cleanup) is `dom.PrintFile` and `dom.PrintImage`; this package validates what it is given and hands it over.
```
Commit.

## Verificación
- `gotest` en `webtyp/print`, en verde y sin `sides ❌` (sin `sides ⚠️` tampoco).
- `gotest` en `webtyp/dom`, todavía en verde.
- **No publicar.** Escribe el resultado en tu archivo de trabajo y sigue con el plan 3.

| Etapa | Archivos |
|---|---|
| 1 | `go.mod`, `go.sum` (solo con `go mod edit`, `go get`, `go mod tidy`) |
| 2 | `print.go`; se borran `print_wasm.go` y `print_nowasm.go` |
| 3 | `buildassets/js.go`, `buildassets/js_test.go` (nuevos), `print_test.go`; se borra `js.go` |
| 4 | `README.md` |
