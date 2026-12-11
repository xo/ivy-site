// Package examples_test runs each example program as a reader runs it, with
// the arguments of its args.txt, in a folder next to a copy of testdata, and
// compares its output with its expected.txt. See docs/CONTENT.md.
//
// With -update, the test writes expected.txt again, and copies up to four
// of the PNG images that each example writes into public/examples/<name>/,
// where a page shows them.
package examples_test

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write expected.txt and the images of public/examples again")

func TestExamples(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("*", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no example")
	}
	tmp := t.TempDir()
	if err := os.CopyFS(filepath.Join(tmp, "testdata"), os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	for _, mainGo := range dirs {
		name := filepath.Dir(mainGo)
		t.Run(name, func(t *testing.T) {
			args, err := os.ReadFile(filepath.Join(name, "args.txt"))
			if err != nil {
				t.Fatalf("the example has no args.txt: %v", err)
			}
			bin := filepath.Join(tmp, "bin", name)
			if out, err := exec.Command("go", "build", "-o", bin, "./"+name).CombinedOutput(); err != nil {
				t.Fatalf("go build ./%s: %v\n%s", name, err, out)
			}
			work := filepath.Join(tmp, name)
			if err := os.MkdirAll(work, 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(bin, strings.Fields(string(args))...)
			cmd.Dir = work
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s %s: %v\n%s", name, args, err, out)
			}
			expected := filepath.Join(name, "expected.txt")
			if *update {
				if err := os.WriteFile(expected, out, 0o644); err != nil {
					t.Fatal(err)
				}
				copyImages(t, work, filepath.Join("..", "public", "examples", name))
				return
			}
			want, err := os.ReadFile(expected)
			if err != nil {
				t.Fatalf("the example has no expected.txt: %v", err)
			}
			if string(out) != string(want) {
				t.Errorf("the output is not expected.txt:\n--- want\n%s--- got\n%s", want, out)
			}
		})
	}
}

// maxImages is the number of images of an example that a page shows.
const maxImages = 4

// copyImages replaces the folder dst with the first maxImages PNG images of
// the folder src.
func copyImages(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.RemoveAll(dst); err != nil {
		t.Fatal(err)
	}
	pngs, err := filepath.Glob(filepath.Join(src, "*.png"))
	if err != nil {
		t.Fatal(err)
	}
	if len(pngs) == 0 {
		return
	}
	pngs = pngs[:min(len(pngs), maxImages)]
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range pngs {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, filepath.Base(p)), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
