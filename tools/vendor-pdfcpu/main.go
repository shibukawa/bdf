// Command vendor-pdfcpu writes the copy of pdfcpu that bdf builds with
// (internal/pdfcpu) from a release of github.com/pdfcpu/pdfcpu:
//
//	go run ./tools/vendor-pdfcpu -version v0.16.3
//
// It downloads the release, copies the packages bdf uses (packages, below)
// without their tests, with LICENSE.txt and the files they embed, rewrites
// the import paths from github.com/pdfcpu/pdfcpu to
// github.com/shibukawa/bdf/internal/pdfcpu, applies the patches of
// tools/vendor-pdfcpu/patches in the order of their names (git apply), then
// copies tools/vendor-pdfcpu/_overlay over the result. internal/pdfcpu is
// removed and written again, so edit the patches and the overlay, not the
// copy.
//
// A package of pdfcpu that the copied ones import and that is not in the
// list stops the command: add it to packages. internal/pdfcpu/UPSTREAM
// records the release.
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
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	upstream = "github.com/pdfcpu/pdfcpu"
	target   = "github.com/shibukawa/bdf/internal/pdfcpu"
)

// packages are the packages of pdfcpu bdf links: converter/pdf imports
// api, filter, pdfcpu, model and types, and these are what they import
// (without the files of excluded).
var packages = []string{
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
}

// excluded are the files of the copied packages that are left out: the
// validation of signatures and the certificates, with the packages sign
// and pkcs7 (crypto/x509, RSA, ECDSA, Ed25519, ML-DSA), which bdf does not
// use. The overlay has what the rest of pdfcpu needs of them.
var excluded = []string{
	"pkg/api/certificate.go",
	"pkg/api/sign.go",
	"pkg/pdfcpu/certificate.go",
	"pkg/pdfcpu/sign.go",
	"pkg/pdfcpu/model/certificate.go",
}

// embedded are the files the copied packages embed (go:embed) in the
// builds bdf makes. The certificates of the EU trusted list are embedded
// only with the build tag pdfcpu_eutl, which bdf does not use; the files
// of that tag are left out with them.
var embedded = []string{
	"pkg/pdfcpu/model/resources/config.yml",
	"pkg/pdfcpu/model/resources/Roboto-Regular.ttf",
}

var skipTag = regexp.MustCompile(`(?m)^//go:build pdfcpu_eutl\s*$`)

func main() {
	log.SetFlags(0)
	version := flag.String("version", "", "the release of pdfcpu to copy (default: the one in internal/pdfcpu/UPSTREAM)")
	out := flag.String("out", "internal/pdfcpu", "the directory to write")
	noPatches := flag.Bool("no-patches", false, "copy and rewrite the import paths only")
	flag.Parse()
	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("run from the root of the bdf repository")
	}
	if *version == "" {
		b, err := os.ReadFile("internal/pdfcpu/UPSTREAM")
		if err != nil {
			log.Fatal("no -version and no internal/pdfcpu/UPSTREAM")
		}
		*version = strings.TrimPrefix(strings.Fields(string(b))[0], upstream+"@")
	}
	src, err := download(*version)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.RemoveAll(*out); err != nil {
		log.Fatal(err)
	}
	if err := copyTree(src, *out); err != nil {
		log.Fatal(err)
	}
	if !*noPatches {
		if err := applyPatches(*out); err != nil {
			log.Fatal(err)
		}
		if err := copyOverlay("tools/vendor-pdfcpu/_overlay", *out); err != nil {
			log.Fatal(err)
		}
	}
	note := fmt.Sprintf("%s@%s\n", upstream, *version)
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
	log.Printf("%s: %s@%s", *out, upstream, *version)
}

// download fetches the release into the module cache, outside the bdf
// module so that its go.mod and go.sum are left alone, and returns its
// directory.
func download(version string) (string, error) {
	tmp, err := os.MkdirTemp("", "vendor-pdfcpu-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	cmd := exec.Command("go", "mod", "download", "-json", upstream+"@"+version)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go mod download %s@%s: %w", upstream, version, err)
	}
	var m struct{ Dir, Error string }
	if err := json.Unmarshal(b, &m); err != nil {
		return "", err
	}
	if m.Error != "" {
		return "", errors.New(m.Error)
	}
	return m.Dir, nil
}

var importPath = regexp.MustCompile(`"` + regexp.QuoteMeta(upstream) + `(/[^"]*)?"`)

func copyTree(src, dst string) error {
	if err := copyFile(filepath.Join(src, "LICENSE.txt"), filepath.Join(dst, "LICENSE.txt")); err != nil {
		return err
	}
	for _, name := range embedded {
		if err := copyFile(filepath.Join(src, name), filepath.Join(dst, name)); err != nil {
			return err
		}
	}
	var missing []string
	for _, pkg := range packages {
		entries, err := os.ReadDir(filepath.Join(src, pkg))
		if err != nil {
			return err
		}
		n := 0
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || slices.Contains(excluded, pkg+"/"+name) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(src, pkg, name))
			if err != nil {
				return err
			}
			if skipTag.Match(b) {
				continue
			}
			for _, m := range importPath.FindAllSubmatch(b, -1) {
				p := strings.TrimPrefix(string(m[1]), "/")
				if !slices.Contains(packages, p) && !slices.Contains(missing, p) {
					missing = append(missing, p)
				}
			}
			b = importPath.ReplaceAllFunc(b, func(m []byte) []byte {
				return bytes.Replace(m, []byte(upstream), []byte(target), 1)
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
		return fmt.Errorf("the copied packages import packages of pdfcpu not in the list: %s", strings.Join(missing, ", "))
	}
	return nil
}

func applyPatches(dst string) error {
	patches, err := filepath.Glob("tools/vendor-pdfcpu/patches/*.patch")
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
			return fmt.Errorf("git apply %s: %w (update the patch for this release of pdfcpu)", p, err)
		}
	}
	return nil
}

func copyOverlay(src, dst string) error {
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
