# pdfcpu, as bdf builds it

This directory is a modified copy of part of [pdfcpu](https://github.com/pdfcpu/pdfcpu), the release named in `UPSTREAM`, written by `go run ./tools/copy-module -name pdfcpu`. Do not edit it here: the command removes and writes it again. The changes are the patches of `tools/copy-module/pdfcpu/patches` and the files of `tools/copy-module/pdfcpu/_overlay`.

pdfcpu is Copyright The pdfcpu Authors and licensed under the Apache License, Version 2.0 (`LICENSE.txt`). The changes and the added files are Copyright The bdf Authors, under the same license. Each changed file says so in a `Modified for bdf` comment after its license header, and each added file in an `Added for bdf` comment.

## What is copied

The packages bdf links (the list in `tools/copy-module/main.go`), without their tests, the files of the list `excluded` there (see below), the command line tool or the files of the build tag `pdfcpu_eutl` (the certificates of the EU trusted list, which bdf does not build with). The files they embed in other builds are copied with them: `pkg/pdfcpu/model/resources/config.yml` and `Roboto-Regular.ttf`. The import paths `github.com/pdfcpu/pdfcpu/...` are `github.com/shibukawa/bdf/internal/pdfcpu/...`.

## What is changed

The libraries pdfcpu shares with bdf are bdf's, so a program holds one of each:

- `0001-klauspost-compress`: FlateDecode and the xref streams use the zlib and flate of `github.com/klauspost/compress` instead of the standard library's (`pkg/filter/flateDecode.go`, `pkg/pdfcpu/model/xreftable.go`).
- `0002-runewidth`: the columns of form field listings are measured with a table of the wide and fullwidth ranges (`pkg/pdfcpu/form/width_bdf.go`, 122 ranges from `golang.org/x/text/width`, which its test compares them with) instead of `github.com/mattn/go-runewidth`, whose table of 2 MiB (2.2 MB of the memory of the bdf command) is built when a program starts. Wide and fullwidth characters take two cells, marks and control characters none, the rest one, ambiguous ones included (go-runewidth's default outside East Asian locales); go-runewidth's grapheme clusters are not. (`golang.org/x/text/width` itself is 16 KB that the PDF converters do not link otherwise.)
- `0008-windows1252`: WinAnsi codes 0x80 to 0x9F are decoded with a table of Windows-1252 (`pkg/pdfcpu/font/fontDict.go`; a test compares it with `golang.org/x/text`) instead of `golang.org/x/text/encoding/charmap`, whose initialization links every code page (88 KB).
- `0009-stringprep`: passwords are prepared (SASLprep) with `internal/stringprep`, the part of `github.com/xdg-go/stringprep` v1.0.4 that SASLprep uses: its code, and its tables as ranges but for the case folding tables B.2 and B.3, which were most of its 257 KB. Its test compares every table, over every code point, and SASLprep with the upstream package (which stays in `go.mod` for that test only).
- `0010-xmp-without-encoding-xml`: a metadata stream is taken for plain text when `model.ValidXMPMeta` (`pkg/pdfcpu/model/xmp_bdf.go`) accepts it, which streams it through bdf's XML reader (`encoding/xmlro` of tinygodriver, through `internal/xmltree`) instead of decoding it with `encoding/xml`; its test compares the two.
- `0004-tiff`: TIFF images are read by bdf's TIFF reader (`internal/tiff`) and written by `image/rowenc` (CMYK, and colours with an unassociated alpha, not compressed), instead of `github.com/hhrutter/tiff` (`pkg/pdfcpu/model/image.go`, `pkg/pdfcpu/writeImage.go`). Every IFD of the chain is a page, as before; a chain that does not read to its end, and pixel data that does not decode, are errors. A bilevel page is a gray image, as the old reader returned it.
- `0012-tiff-without-registration`: `CreateImageResources` recognizes a TIFF file by its header (`imageConfig`, `pkg/pdfcpu/model/tiffimage_bdf.go`): bdf's TIFF reader does not register the format `tiff` with the image package as `github.com/hhrutter/tiff` did, which linked the reader into every program of the PDF converter (178 KB of the PDF module of the site). `tiffimage_bdf_test.go` imports the TIFF files of `internal/tiff`.

What bdf does not use is left out, with what it links:

- `0005-default-configuration`: `model.NewDefaultConfiguration` is the built-in configuration (`NewStatelessConfiguration`), as pdfcpu's is with `ConfigPath` `disable`. No configuration directory, `config.yml`, font or certificate is read or created; pdfcpu reached the code for them (YAML, the installation of fonts with `encoding/gob`, Roboto) from `model.NewContext` whenever a context was made without a configuration.
- `0006-dct-without-gob`: the DCTDecode filter writes the image it decodes as a header and the samples (`pkg/filter/dctimage_bdf.go`) instead of with `encoding/gob`; the extraction of CMYK images reads it back with `filter.DecodeDCTCMYK`.
- `0007-no-network`: the copy makes no network request and does not import `net` or `net/http` (with them, the TLS, DNS and HTTP code). Links are assessed as pdfcpu does offline (`validate`: none is requested), and the remote images of image boxes are not fetched (`primitives`). The checks of URLs are left, with `internal/netutil.BlockedAddr` on a `netip.Addr`.

- The validation of signatures and the certificates are left out (`excluded` in `tools/copy-module/main.go`: `pkg/api/certificate.go`, `pkg/api/sign.go`, `pkg/pdfcpu/certificate.go`, `pkg/pdfcpu/sign.go`, `pkg/pdfcpu/model/certificate.go`, and the packages `sign` and `pkcs7`), and with them `crypto/x509`, RSA, ECDSA, Ed25519 and ML-DSA. `certificate_bdf.go` in `pkg/pdfcpu` and `pkg/pdfcpu/model` keeps the errors and the variables the rest of pdfcpu names.
- The configuration files are read as pdfcpu reads them on js, without YAML, in every build: `parseConfig.go` and `parseConfig_js.go` are left out (`excluded`), and `pkg/pdfcpu/model/parseConfig_bdf.go` is `parseConfig_js.go`. bdf reads no configuration file (`0005-default-configuration`), but the YAML package compiled a regular expression at init, which linked `regexp` (with YAML, some 140 KB).
- `0013-page-selection-at-first-use`: the regular expression of page selections (`api.ParsePageSelection`) is compiled when first used, not at init, so that a program that does not select pages does not link `regexp`.
- `0011-no-installed-fonts`: installing a font, and reading one installed, fail with `font.ErrInstalledFontsUnavailable` (`pkg/font/gob_bdf.go`) instead of writing and reading `encoding/gob` files in the configuration directory, which the copy does not have. The core fonts are not installed fonts.

These, with the changes above, make a program of `converter/pdf` alone 2.8 MB (24%) smaller: 11.52 MB to 8.70 MB (linux/amd64, stripped).

And the copy builds with TinyGo (the browser converters of the npm packages), which used to be done to a copy made at each build:

- `0003-tinygo`: `crypto/rand.Text`, `os.SameFile` and `os.Root` are not in TinyGo. The calls go through `fileutil.RandomText` and `sameFile`, which are the standard ones in other builds (`*_bdf.go`, `*_bdf_tinygo.go`), and `imageBoxLocal_tinygo.go` refuses the local images of an image box, as pdfcpu does on js.

## Updating

```sh
go run ./tools/copy-module -name pdfcpu -version vX.Y.Z
go build ./... && go test ./internal/pdfcpu/... ./converter/...
```

A patch that does not apply to the new release stops the command. To change a patch, write the copy without patches (`-no-patches -out /tmp/a`) and with the patches before it into another directory, edit, and write the difference (`diff -ruN`, with the paths one directory deep) over the patch. A package of pdfcpu that the copied ones start importing stops the command too: add it to the list.
