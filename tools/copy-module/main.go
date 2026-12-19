// Command copy-module writes the copies of other modules that bdf builds
// with, from their releases: pdfcpu (internal/pdfcpu), go-readability
// (internal/readability) with go-shiori/dom (internal/dom), and go-brrr
// (internal/brrr).
//
//	go run ./tools/copy-module -name pdfcpu [-version v0.16.3]
//
// It downloads the release (by default the one the copy's UPSTREAM file
// names), copies the packages bdf uses (modules, below) without their
// tests, with the license and the files they embed, rewrites the import
// paths of the module to the copy's, formats it (gofmt), applies the
// patches of tools/copy-module/NAME/patches in the order of their names
// (git apply), then copies tools/copy-module/NAME/_overlay over the result.
// The copy is removed and written again, so edit the patches and the
// overlay, not the copy.
//
// A package of the module that the copied ones import and that is not in
// the list stops the command: add it to the list. UPSTREAM records the
// release.
//
// To change the copy: run the command with -no-patches into a scratch
// directory (-out), edit, and write the difference against the patched
// copy as a new patch (diff -ruN old new, paths one directory deep).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// A module is a module bdf keeps a copy of.
type module struct {
	// path is the module's path, and target the copy's import path (its
	// directory is the part after github.com/shibukawa/bdf/).
	path, target string
	// license are the files of the license, copied as they are.
	license []string
	// packages are the directories of the packages bdf links ("." for the
	// module's root).
	packages []string
	// excluded are files of the copied packages that are left out.
	excluded []string
	// embedded are the files the copied packages embed (go:embed) in the
	// builds bdf makes.
	embedded []string
	// skipTag leaves out the files with this build constraint.
	skipTag string
	// assembly copies the .s files of the packages too.
	assembly bool
}

var modules = map[string]module{
	// The packages of pdfcpu bdf links: converter/pdf imports api, filter,
	// pdfcpu, model and types, and these are what they import (without the
	// excluded files: the validation of signatures and the certificates,
	// with the packages sign and pkcs7, and so crypto/x509, RSA, ECDSA,
	// Ed25519 and ML-DSA; the overlay has what the rest needs of them). The
	// certificates of the EU trusted list are embedded only with the build
	// tag pdfcpu_eutl, which bdf does not use; its files are left out.
	"pdfcpu": {
		path:    "github.com/pdfcpu/pdfcpu",
		target:  "github.com/shibukawa/bdf/internal/pdfcpu",
		license: []string{"LICENSE.txt"},
		packages: []string{
			"internal/contextutil",
			"internal/corefont/metrics",
			"internal/fileutil",
			"internal/filter/lzw",
			"internal/inputlimit",
			"internal/netutil",
			"pkg/api",
			"pkg/filter",
			"pkg/font",
			"pkg/log",
			"pkg/pdfcpu",
			"pkg/pdfcpu/color",
			"pkg/pdfcpu/create",
			"pkg/pdfcpu/draw",
			"pkg/pdfcpu/fault",
			"pkg/pdfcpu/font",
			"pkg/pdfcpu/form",
			"pkg/pdfcpu/format",
			"pkg/pdfcpu/matrix",
			"pkg/pdfcpu/model",
			"pkg/pdfcpu/primitives",
			"pkg/pdfcpu/safemath",
			"pkg/pdfcpu/sanitize",
			"pkg/pdfcpu/scan",
			"pkg/pdfcpu/types",
			"pkg/pdfcpu/validate",
		},
		excluded: []string{
			"pkg/api/certificate.go",
			"pkg/api/sign.go",
			"pkg/pdfcpu/certificate.go",
			"pkg/pdfcpu/sign.go",
			"pkg/pdfcpu/model/certificate.go",
			// the configuration files: the copy reads them as pdfcpu does
			// on js, without YAML (_overlay: parseConfig_bdf.go)
			"pkg/pdfcpu/model/parseConfig.go",
			"pkg/pdfcpu/model/parseConfig_js.go",
		},
		embedded: []string{
			"pkg/pdfcpu/model/resources/config.yml",
			"pkg/pdfcpu/model/resources/Roboto-Regular.ttf",
		},
		skipTag: "pdfcpu_eutl",
	},
	// go-readability, which converter/html extracts the article of a page
	// with: the package and the two it imports (not its command).
	"readability": {
		path:     "codeberg.org/readeck/go-readability/v2",
		target:   "github.com/shibukawa/bdf/internal/readability",
		license:  []string{"LICENSE"},
		packages: []string{".", "internal/re2go", "render"},
	},
	// go-shiori/dom, the DOM functions go-readability works with, without
	// its parser.go: Parse guesses the encoding of a page with chardet and
	// x/net/html/charset, whose index (initialized when the package is)
	// links every legacy encoding. bdf parses pages itself (webdoc) and
	// gives go-readability the tree. The overlay has FastParse.
	"dom": {
		path:     "github.com/go-shiori/dom",
		target:   "github.com/shibukawa/bdf/internal/dom",
		license:  []string{"LICENSE"},
		packages: []string{"."},
		excluded: []string{"parser.go"},
	},
	// go-brrr, the Brotli of WOFF2 and of Parquet: the package and the two
	// it imports, with the assembly of the encoder. The patch builds the
	// encoder's hash table of the static dictionary when the first
	// compressor is made rather than at init, so that a program that only
	// decompresses (the browser's converters, bdf_nowoff2enc) links neither
	// the table (128 KB) nor what it is built from (128 KB).
	"brrr": {
		path:     "github.com/molecule-man/go-brrr",
		target:   "github.com/shibukawa/bdf/internal/brrr",
		license:  []string{"LICENSE"},
		packages: []string{".", "internal/core", "internal/encoder"},
		embedded: []string{"internal/core/dictionary.bin"},
		assembly: true,
	},
}

func main() {
	log.SetFlags(0)
	name := flag.String("name", "", "the module to copy: "+strings.Join(names(), ", "))
	version := flag.String("version", "", "the release to copy (default: the one in the copy's UPSTREAM)")
	out := flag.String("out", "", "the directory to write (default: the copy's)")
	noPatches := flag.Bool("no-patches", false, "copy and rewrite the import paths only")
	flag.Parse()
	m, ok := modules[*name]
	if !ok {
		log.Fatalf("-name is one of %s", strings.Join(names(), ", "))
	}
	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("run from the root of the bdf repository")
	}
	dir := strings.TrimPrefix(m.target, "github.com/shibukawa/bdf/")
	if *out == "" {
		*out = dir
	}
	if *version == "" {
		b, err := os.ReadFile(filepath.Join(dir, "UPSTREAM"))
		if err != nil {
			log.Fatalf("no -version and no %s/UPSTREAM", dir)
		}
		*version = strings.TrimPrefix(strings.Fields(string(b))[0], m.path+"@")
	}
	src, err := download(m.path, *version)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.RemoveAll(*out); err != nil {
		log.Fatal(err)
	}
	if err := m.copyTree(src, *out); err != nil {
		log.Fatal(err)
	}
	// the patches apply to the copy as gofmt writes it (go-readability has
	// files that it does not)
	if b, err := exec.Command("gofmt", "-l", "-w", *out).CombinedOutput(); err != nil {
		log.Fatalf("gofmt -w %s: %s%v", *out, b, err)
	}
	if !*noPatches {
		if err := applyPatches(filepath.Join("tools/copy-module", *name, "patches"), *out); err != nil {
			log.Fatal(err)
		}
		if err := copyOverlay(filepath.Join("tools/copy-module", *name, "_overlay"), *out); err != nil {
			log.Fatal(err)
		}
	}
	note := fmt.Sprintf("%s@%s\n", m.path, *version)
	if err := os.WriteFile(filepath.Join(*out, "UPSTREAM"), []byte(note), 0o644); err != nil {
		log.Fatal(err)
	}
	if !*noPatches {
		gofmt := exec.Command("gofmt", "-l", *out)
		gofmt.Stderr = os.Stderr
		if b, err := gofmt.Output(); err != nil || len(b) > 0 {
			log.Fatalf("gofmt -l %s: %s%v", *out, b, err)
		}
	}
	log.Printf("%s: %s@%s", *out, m.path, *version)
}

func names() []string {
	var n []string
	for k := range modules {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// download fetches a release into the module cache, outside the bdf
// module so that its go.mod and go.sum are left alone, and returns its
// directory.
func download(mod, version string) (string, error) {
	tmp, err := os.MkdirTemp("", "copy-module-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	cmd := exec.Command("go", "mod", "download", "-json", mod+"@"+version)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go mod download %s@%s: %w", mod, version, err)
	}
	var r struct{ Dir, Error string }
	if err := json.Unmarshal(b, &r); err != nil {
		return "", err
	}
	if r.Error != "" {
		return "", errors.New(r.Error)
	}
	return r.Dir, nil
}

func (m module) copyTree(src, dst string) error {
	importPath := regexp.MustCompile(`"` + regexp.QuoteMeta(m.path) + `(/[^"]*)?"`)
	var skip *regexp.Regexp
	if m.skipTag != "" {
		skip = regexp.MustCompile(`(?m)^//go:build ` + regexp.QuoteMeta(m.skipTag) + `\s*$`)
	}
	for _, name := range append(slices.Clone(m.license), m.embedded...) {
		if err := copyFile(filepath.Join(src, name), filepath.Join(dst, name)); err != nil {
			return err
		}
	}
	var missing []string
	for _, pkg := range m.packages {
		entries, err := os.ReadDir(filepath.Join(src, pkg))
		if err != nil {
			return err
		}
		n := 0
		for _, e := range entries {
			name := e.Name()
			source := strings.HasSuffix(name, ".go") || m.assembly && strings.HasSuffix(name, ".s")
			if e.IsDir() || !source || strings.HasSuffix(name, "_test.go") || slices.Contains(m.excluded, path.Join(pkg, name)) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(src, pkg, name))
			if err != nil {
				return err
			}
			if skip != nil && skip.Match(b) {
				continue
			}
			for _, sub := range importPath.FindAllSubmatch(b, -1) {
				p := strings.TrimPrefix(string(sub[1]), "/")
				if p == "" {
					p = "."
				}
				if !slices.Contains(m.packages, p) && !slices.Contains(missing, p) {
					missing = append(missing, p)
				}
			}
			b = importPath.ReplaceAllFunc(b, func(s []byte) []byte {
				return bytes.Replace(s, []byte(m.path), []byte(m.target), 1)
			})
			if err := writeFile(filepath.Join(dst, pkg, name), b); err != nil {
				return err
			}
			n++
		}
		if n == 0 {
			return fmt.Errorf("%s: no Go files", pkg)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("the copied packages import packages of %s not in the list: %s", m.path, strings.Join(missing, ", "))
	}
	return nil
}

func applyPatches(dir, dst string) error {
	patches, err := filepath.Glob(filepath.Join(dir, "*.patch"))
	if err != nil {
		return err
	}
	slices.Sort(patches)
	for _, p := range patches {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		cmd := exec.Command("git", "apply", "--unsafe-paths", "--directory="+dst, abs)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git apply %s: %w (update the patch for this release)", p, err)
		}
	}
	return nil
}

func copyOverlay(src, dst string) error {
	if _, err := os.Stat(src); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(dst, rel))
	})
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFile(dst, b)
}

func writeFile(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, b, 0o644)
}
