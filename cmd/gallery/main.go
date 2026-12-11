// Command gallery copies the pages of the gallery from a run of the review of
// ivy into the site, with the facts that the review measured for each page.
// The review draws each document of its corpus with ivy and with the programs
// of reference, such as Microsoft Office, LibreOffice and pdfLaTeX, and
// compares the pages (see D5).
//
// It reads gallery/pages.json, the pages to show, and the report.json and the
// images of the run, and writes:
//
//   - public/gallery/<slug>/ivy.png, reference.png and difference.png, the
//     page of ivy, the page of the reference and the difference of the two.
//   - public/gallery/<slug>/ivy.jpg and reference.jpg, the small images.
//   - src/data/gallery.json, the facts of each page and of the run.
//   - public/og.png, the image of the links to the site, from the pages with
//     "og": true.
//
// The review runs in the repository of ivy, so the run is not in this
// repository. Run this program again when the site moves to a new release of
// ivy:
//
//	go run ./cmd/gallery -review ~/.cache/ivy-ci/review-r11 -ivy v0.6.1 -commit 759786f
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

func main() {
	review := flag.String("review", "", "the folder of a run of the review of ivy")
	ivyVersion := flag.String("ivy", "", "the version of ivy that the run drew, such as v0.6.1")
	commit := flag.String("commit", "", "the commit of ivy that the run drew")
	list := flag.String("list", "gallery/pages.json", "the pages to show")
	flag.Parse()
	if *review == "" || *ivyVersion == "" || *commit == "" {
		log.Fatal("usage: gallery -review <folder> -ivy <version> -commit <commit>")
	}
	if err := run(*review, *ivyVersion, *commit, *list); err != nil {
		log.Fatal(err)
	}
}

// pick is a page of gallery/pages.json.
type pick struct {
	Slug     string `json:"slug"`
	Document string `json:"document"`
	Page     int    `json:"page"`
	Title    string `json:"title"`
	Caption  string `json:"caption"`
	// OG puts the page in public/og.png.
	OG bool `json:"og"`
}

// report is the part of the report.json of a run that the gallery reads.
type report struct {
	Created   string     `json:"created"`
	DPI       float64    `json:"dpi"`
	Documents []document `json:"documents"`
	Programs  []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"programs"`
}

type document struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	URL     string `json:"url"`
	License string `json:"license"`
	Source  string `json:"source"`
	Pages   int    `json:"pages"`
	Rows    []row  `json:"rows"`
}

type row struct {
	Page            int         `json:"page"`
	Ivy             pageImage   `json:"ivy"`
	References      []reference `json:"references"`
	PrimaryRef      string      `json:"primary_reference"`
	PrimaryRenderer string      `json:"primary_renderer"`
	Score           *struct {
		Class      string `json:"class"`
		Confidence string `json:"confidence"`
		Text       *struct {
			IvyWords       int `json:"ivy_words"`
			ReferenceWords int `json:"reference_words"`
			Matched        int `json:"matched"`
		} `json:"text"`
	} `json:"score"`
}

// pageImage is an image of a page in the folder of the run.
type pageImage struct {
	Image string `json:"image"`
	Thumb string `json:"thumb"`
	Size  struct {
		X int `json:"X"`
		Y int `json:"Y"`
	} `json:"size"`
}

type reference struct {
	pageImage
	Diff          string `json:"diff"`
	Reference     string `json:"reference"`
	ReferenceName string `json:"reference_name"`
	Renderer      string `json:"renderer"`
	Name          string `json:"name"`
	Metric        *struct {
		Blurred float64 `json:"blurred"`
	} `json:"metric"`
}

// Gallery is src/data/gallery.json.
type Gallery struct {
	// Ivy and Commit are the version and the commit of ivy that drew the
	// pages, and Created is the time of the run.
	Ivy     string `json:"ivy"`
	Commit  string `json:"commit"`
	Created string `json:"created"`
	// DPI is the resolution of every image, in dots for each inch.
	DPI float64 `json:"dpi"`
	// Documents is the number of documents of the run.
	Documents int `json:"documents"`
	// Programs are the programs of reference of the run, with their versions.
	Programs []Program `json:"programs"`
	Pages    []Page    `json:"pages"`
}

// Program is a program of reference, with its version.
type Program struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Page is one page of the gallery.
type Page struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Caption string `json:"caption"`
	// Kind is the kind of the document in the review, such as docx.
	Kind string `json:"kind"`
	// Document is the name of the document in the corpus of the review, URL
	// the address of the file at the commit of its project, Source the
	// project and License the license of the file.
	Document string `json:"document"`
	URL      string `json:"url"`
	Source   string `json:"source"`
	License  string `json:"license"`
	// Page is the page, from 1, of the Pages of the document.
	Page   int `json:"page"`
	Pages  int `json:"pages"`
	Width  int `json:"width"`
	Height int `json:"height"`
	// Reference is the program that made the page of reference, such as
	// Microsoft Office, and Renderer the program that drew it from the PDF
	// file of that program, such as MuPDF. They are the same program when the
	// reference draws its own image.
	Reference string `json:"reference"`
	Renderer  string `json:"renderer"`
	// Difference is the mean difference of the grey levels of the two pages
	// after a box blur of 5 by 5 pixels, from 0 to 255, lower is closer. It
	// is Blurred of the metric of the review of ivy (D5).
	Difference float64 `json:"difference"`
	// Class and Confidence are the class of the page in the review, such as
	// pass or missing, and how sure the review is of it.
	Class      string `json:"class"`
	Confidence string `json:"confidence"`
	// IvyWords, ReferenceWords and MatchedWords count the words of the two
	// pages and the words that are at the same place on both. They are 0 for
	// a page without text.
	IvyWords       int `json:"ivy_words"`
	ReferenceWords int `json:"reference_words"`
	MatchedWords   int `json:"matched_words"`
}

func run(dir, ivyVersion, commit, list string) error {
	var picks []pick
	if err := readJSON(list, &picks); err != nil {
		return err
	}
	var rep report
	if err := readJSON(filepath.Join(dir, "report.json"), &rep); err != nil {
		return err
	}
	docs := make(map[string]document, len(rep.Documents))
	for _, d := range rep.Documents {
		docs[d.Name] = d
	}
	g := Gallery{
		Ivy:       ivyVersion,
		Commit:    commit,
		Created:   rep.Created,
		DPI:       rep.DPI,
		Documents: len(rep.Documents),
	}
	for _, p := range rep.Programs {
		g.Programs = append(g.Programs, Program{Name: p.Name, Version: p.Version})
	}
	if err := os.RemoveAll(filepath.Join("public", "gallery")); err != nil {
		return err
	}
	for _, p := range picks {
		page, err := copyPage(dir, docs, p)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Slug, err)
		}
		g.Pages = append(g.Pages, page)
		fmt.Printf("%s: %s page %d, %s, difference %.2f, %s\n", p.Slug, p.Document, p.Page, page.Reference, page.Difference, page.Class)
	}
	b, err := json.MarshalIndent(g, "", "    ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join("src", "data", "gallery.json"), append(b, '\n'), 0o644); err != nil {
		return err
	}
	var og []string
	for _, p := range picks {
		if p.OG {
			og = append(og, p.Slug)
		}
	}
	return writeOG(og)
}

// copyPage copies the images of the page p from the run in dir, and returns
// its facts.
func copyPage(dir string, docs map[string]document, p pick) (Page, error) {
	d, ok := docs[p.Document]
	if !ok {
		return Page{}, fmt.Errorf("%s is not in the run", p.Document)
	}
	var r *row
	for i := range d.Rows {
		if d.Rows[i].Page == p.Page {
			r = &d.Rows[i]
		}
	}
	if r == nil {
		return Page{}, fmt.Errorf("the run did not compare page %d of %s", p.Page, p.Document)
	}
	var ref *reference
	for i := range r.References {
		x := &r.References[i]
		if x.Reference == r.PrimaryRef && x.Renderer == r.PrimaryRenderer {
			ref = x
		}
	}
	if ref == nil || ref.Metric == nil {
		return Page{}, errors.New("the page has no reference")
	}
	out := filepath.Join("public", "gallery", p.Slug)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return Page{}, err
	}
	for src, dst := range map[string]string{
		r.Ivy.Image: "ivy.png",
		r.Ivy.Thumb: "ivy.jpg",
		ref.Image:   "reference.png",
		ref.Thumb:   "reference.jpg",
		ref.Diff:    "difference.png",
	} {
		if err := copyFile(filepath.Join(dir, src), filepath.Join(out, dst)); err != nil {
			return Page{}, err
		}
	}
	name := ref.ReferenceName
	if name == "" {
		// The reference of a PDF file is the file, drawn by a renderer.
		name = "the PDF file"
	}
	page := Page{
		Slug:       p.Slug,
		Title:      p.Title,
		Caption:    p.Caption,
		Kind:       d.Kind,
		Document:   p.Document,
		URL:        sourceURL(d.URL, d.Source),
		Source:     d.Source,
		License:    d.License,
		Page:       p.Page,
		Pages:      d.Pages,
		Width:      r.Ivy.Size.X,
		Height:     r.Ivy.Size.Y,
		Reference:  name,
		Renderer:   ref.Name,
		Difference: ref.Metric.Blurred,
	}
	if s := r.Score; s != nil {
		page.Class, page.Confidence = s.Class, s.Confidence
		if t := s.Text; t != nil {
			page.IvyWords, page.ReferenceWords, page.MatchedWords = t.IvyWords, t.ReferenceWords, t.Matched
		}
	}
	return page, nil
}

// The size of public/og.png, which the sites of links show.
const ogWidth, ogHeight = 1200, 630

// writeOG writes public/og.png: the pages of ivy of the gallery pages slugs,
// side by side and as high as fits, on a dark background.
func writeOG(slugs []string) error {
	const margin, gap = 40, 32
	var imgs []image.Image
	sum := 0.0
	for _, slug := range slugs {
		img, err := readPNG(filepath.Join("public", "gallery", slug, "ivy.png"))
		if err != nil {
			return err
		}
		imgs = append(imgs, img)
		b := img.Bounds()
		sum += float64(b.Dx()) / float64(b.Dy())
	}
	if len(imgs) == 0 {
		return errors.New(`no page of the gallery has "og": true`)
	}
	// The height at which the pages fill the width.
	h := min(ogHeight-2*margin, int(float64(ogWidth-2*margin-gap*(len(imgs)-1))/sum))
	total := gap * (len(imgs) - 1)
	for _, img := range imgs {
		b := img.Bounds()
		total += b.Dx() * h / b.Dy()
	}
	dst := image.NewRGBA(image.Rect(0, 0, ogWidth, ogHeight))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.RGBA{0x1b, 0x2b, 0x22, 0xff}), image.Point{}, draw.Src)
	x, y := (ogWidth-total)/2, (ogHeight-h)/2
	for _, img := range imgs {
		b := img.Bounds()
		w := b.Dx() * h / b.Dy()
		draw.CatmullRom.Scale(dst, image.Rect(x, y, x+w, y+h), img, b, draw.Src, nil)
		x += w + gap
	}
	f, err := os.Create(filepath.Join("public", "og.png"))
	if err != nil {
		return err
	}
	if err := png.Encode(f, dst); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func readPNG(name string) (image.Image, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func readJSON(name string, v any) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// sourceURL returns the address of the file of a document. The corpus of the
// review names a file of the repository of ivy as repo:<path>, with its
// source xo/ivy@<commit>, and this gives its address on GitHub at that
// commit. The other files have their address already.
func sourceURL(url, source string) string {
	path, ok := strings.CutPrefix(url, "repo:")
	if !ok {
		return url
	}
	_, commit, _ := strings.Cut(source, "@")
	return "https://github.com/xo/ivy/blob/" + commit + "/" + path
}
