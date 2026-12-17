# print
<img src="docs/img/badges.svg">

Print PDFs and images directly from the browser without extra steps.

```go
if err := print.PDF(reportBytes); err != nil {
    // empty or non-PDF payload
}
if err := print.Image(photoURL); err != nil {
    // empty or unsafe URL
}
```

## Silent printing on clinic workstations

Web browsers cannot bypass the print dialog from page code alone. On managed
workstations, launch Chrome/Edge with `--kiosk-printing` (or enable Edge's
`SilentPrintingEnabled` policy) to send print jobs directly to the default
printer using the exact same call.

## CSP

`print/buildassets` declares `js.Script{BlobMedia: true}` to `sitec`, which enables `frame-src`/`img-src`/`media-src
blob:` in `csp.json` for apps that print, while other apps stay locked down. The browser work (hidden frame, print
dialog, cleanup) is `dom.PrintFile` and `dom.PrintImage`; this package validates what it is given and hands it over.
