# PLAN — borrar `print.HTML`

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina solo: cuando la verificación final pase, no preguntes nada; deja el resultado en tu archivo de trabajo.

Master: `webtyp/docs/PRINTHTML_CSP_MASTER_PLAN.md` (D3). Ejecución local. Antes: fase 3 (`dom`: `Reference.PrintFrame`).

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Por qué
`print.HTML` carga el HTML en un iframe `blob:` oculto que hereda `style-src 'self'`: imprime sin estilos. Su único consumidor, `components/mediaviewer`, ya muestra ese mismo HTML en un iframe visible y pasa a imprimirlo con `dom` `Reference.PrintFrame()` (fase 5), que aplica los estilos por CSSOM. Uno solo camino: `print.HTML` se borra. `PDF` e `Image` no cambian.

## Etapa 1 — borrar (exacto)
- `print.go`: la función `HTML` completa con su comentario (líneas 35–43 hoy) y las dos líneas del ejemplo del paquete `if err := print.HTML(voucherHTML)…` / `// empty HTML` / `}`. Primera línea del comentario del paquete: `// Package print sends PDFs and images straight to the browser's print dialog`. Si `bytes` queda sin uso, quita el import (lo usa `validatePDF`: compruébalo con el compilador vía `gotest`).
- `print_wasm.go`: la función `printHTML` y la constante `htmlMIME`.
- `print_nowasm.go`: `printHTML` y su comentario.
- `print_test.go`: `TestHTMLValidation` completo.
- `README.md` y `docs/*`: toda mención de `HTML` como algo que `print` imprime; agrega una línea: «HTML documents are printed by the viewer that shows them: `dom` `Reference.PrintFrame()` applies their styles under a strict CSP.»

Comprobar: `grep -rn "printHTML\|htmlMIME\|func HTML\|print.HTML" .` → vacío.

## Verificación
`gotest` verde en `webtyp/print`. No publicar.

| Etapa | Archivos |
|---|---|
| 1 | `print.go`, `print_wasm.go`, `print_nowasm.go`, `print_test.go`, `README.md`, `docs/*` |
