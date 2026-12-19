# go-shiori/dom, as bdf builds it

This directory is a modified copy of [go-shiori/dom](https://github.com/go-shiori/dom), the version named in `UPSTREAM`, written by `go run ./tools/copy-module -name dom`. Do not edit it here: the command removes and writes it again. The changes are the files of `tools/copy-module/dom/_overlay` and the files left out in `tools/copy-module/main.go`. go-readability (`internal/readability`) works on the trees bdf parses with it.

go-shiori/dom is Copyright Radhi Fadlillah, under the MIT License (`LICENSE`). The changes and the added files are Copyright The bdf Authors, under the same license. Each added file says so in an `Added for bdf` comment. The import path `github.com/go-shiori/dom` is `github.com/shibukawa/bdf/internal/dom`.

## What is changed

- `parser.go` is left out, with `Parse`: it guessed the encoding of a page with `github.com/gogs/chardet` and decoded it with `golang.org/x/net/html/charset`, whose index of labels is a map made when the package is initialized, so importing the package linked every legacy encoding of `golang.org/x/text` (and chardet's tables) into every program of the HTML converter. bdf decodes pages itself (`converter/internal/webdoc`) and gives go-readability the tree. `parser_bdf.go` has `FastParse`, which reads UTF-8.

## Updating

```sh
go run ./tools/copy-module -name dom -version vX.Y.Z
go build ./... && go test ./internal/readability/... ./converter/html/...
```
