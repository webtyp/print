# Plan F2b: `webtyp/print`

## Ecosystem search
- Ningún repo en `webtyp/*` ni `veltylabs/*` imprime documentos (`window.print`, `iframe.contentWindow.print`).
- `webtyp/pdf` genera bytes de PDF en el navegador; `webtyp/print` es la pieza independiente que los envía a imprimir (D1, D3, D4).
- **Decisión:** repositorio nuevo `webtyp/print` creado con `gonew`.

## Puerta de diseño (`api-design`)
1. **Prior art:** [Print.js](https://printjs.crabbly.com/) (iframe oculto con `blob:` + `contentWindow.print()`), Chromium [`--kiosk-printing`](https://peter.sh/experiments/chromium-command-line-switches/) (`chrome/common/chrome_switches.cc`), Microsoft Edge [`SilentPrintingEnabled`](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-policies#silentprintingenabled).
2. **Novice-name test:** `print.PDF(data)` y `print.Image(url)` — verbo/paquete + tipo de documento, sin flags ni `any`.
3. **Complexity ledger:** +1 librería (2 funciones), +0 caminos paralelos; usado tanto por `components/mediaviewer` como por módulos que imprimen sin mostrar.
4. **Where:** `webtyp/print` (declara `js.Script{BlobMedia: true}` en `js.go` para CSP opt-in automático vía `sitec`).
5. **What it deletes:** nada (capacidad nueva del framework).

## Seguridad (D4)
- `PDF(data)` exige cabecera `%PDF-` y siempre crea `Blob` con `type: "application/pdf"` (nunca HTML arbitrario en un `blob:` iframe).
- `Image(url)` valida URL no vacía y rechaza esquemas peligrosos (`javascript:`, `data:` no imagen); construye el `<img>` por DOM API sin `innerHTML` (compatible con Trusted Types).
- `URL.revokeObjectURL` se ejecuta en `afterprint` y con temporizador de respaldo.

## Verificación
- `langc sync .` + `gotest` en `webtyp/print`.
EOF
