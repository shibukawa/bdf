# Generated codec package

`webpw` is libwebp (v1.6.0, encoder only) compiled to WebAssembly with
wasi-sdk and translated to pure Go with
[shibukawa/wasm2go-fork](https://github.com/shibukawa/wasm2go-fork) (branch
`pgmem`). No cgo and no wasm runtime are needed; building with
`-tags bdf_nowebpenc` (or `bdf_noconv`) leaves it out entirely.

The translation uses the fork's options that keep a regenerated tree
diff-friendly: `-symbol-names` (functions are named after the wasm name
section, not their index), `-group-files` (one file per subject such as
`vp8_enc.go` instead of one multi-megabyte file), `-addr-consts` (static-data
addresses as named constants so a relinked data layout does not rewrite every
function body), and DCE rooted at `_initialize`, `encode`, `malloc` and `free`.

`webpwsimd` is the same encoder with libwebp's SSE2/SSE4.1 kernels compiled
through wasm SIMD (emscripten's compat headers in `tools/webp/emcompat`) and
translated with the fork's `-simd=go127`, which carries every v128 in
`simd/archsimd` vector registers. Every file of it is constrained to
`goexperiment.simd && go1.27 && !go1.28 && (amd64 || arm64)`, so it is
compiled only by a `GOEXPERIMENT=simd` build on Go 1.27; `imgconv` selects
it by build tag (`webp_simd.go`) and uses `webpw` everywhere else
(`webp_scalar.go`). On amd64 it needs AVX2 at run time and panics at init
without it. The pair-carrier variants wasm2go also emits are dropped from
it, since `webpw` covers every other build.

Regenerate with `tools/gen-codecs.sh` (`webpw`) and `SIMD=1 tools/gen-codecs.sh`
(`webpwsimd`); the C entry point is `tools/webp/webp.c` and the translator
driver is `tools/gen-webp`.
