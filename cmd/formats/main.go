// Command formats writes src/data/generated/formats.json, the table of the
// format packages of the ivy of go.mod, for the directive ::formats. It reads
// the name, the extensions and the mime types from the Format value of each
// package, so the table is the one of that release. scripts/prepare.mjs runs
// it before each build.
//
//	go run ./cmd/formats
package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/xo/ivy"
	"github.com/xo/ivy/camera"
	"github.com/xo/ivy/chm"
	"github.com/xo/ivy/comic"
	"github.com/xo/ivy/csv"
	"github.com/xo/ivy/djvu"
	"github.com/xo/ivy/docx"
	"github.com/xo/ivy/emf"
	"github.com/xo/ivy/epub"
	"github.com/xo/ivy/fb2"
	"github.com/xo/ivy/html"
	"github.com/xo/ivy/iwork"
	"github.com/xo/ivy/latex"
	"github.com/xo/ivy/markdown"
	"github.com/xo/ivy/mobi"
	"github.com/xo/ivy/msdoc"
	"github.com/xo/ivy/msppt"
	"github.com/xo/ivy/msxls"
	"github.com/xo/ivy/odf"
	"github.com/xo/ivy/ora"
	"github.com/xo/ivy/pdf"
	"github.com/xo/ivy/pptx"
	"github.com/xo/ivy/ps"
	"github.com/xo/ivy/psd"
	"github.com/xo/ivy/pub"
	"github.com/xo/ivy/rtf"
	"github.com/xo/ivy/text"
	"github.com/xo/ivy/vsdx"
	"github.com/xo/ivy/xlsx"
	"github.com/xo/ivy/xps"
)

// entry is a format package, with what it opens in a few words.
type entry struct {
	pkg     string
	format  ivy.Format
	summary string
}

// entries are the format packages, in the order of the table. The summary of
// a package comes from the table of the packages of the README of ivy.
var entries = []entry{
	{"docx", docx.Format, "Word 2007 and later: the pages, the thumbnail and the properties"},
	{"msdoc", msdoc.Format, "Word 97 to 2003 and Word 6: the pages, the thumbnail and the properties"},
	{"rtf", rtf.Format, "RTF: the pages and the properties"},
	{"xlsx", xlsx.Format, "Excel 2007 and later: every sheet on pages, as printing does, with the charts"},
	{"msxls", msxls.Format, "Excel 97 to 2003 and Excel 5: every sheet on pages, with the charts"},
	{"csv", csv.Format, "CSV, TSV and TAB: the rows as one table on pages"},
	{"pptx", pptx.Format, "PowerPoint 2007 and later: one page for each slide"},
	{"msppt", msppt.Format, "PowerPoint 97 to 2003: one page for each slide"},
	{"odf", odf.Format, "OpenDocument: the texts, the spreadsheets, the presentations and the drawings"},
	{"vsdx", vsdx.Format, "Visio: the pages of .vsdx and of the binary .vsd files of Visio 2000 to 2010"},
	{"pub", pub.Format, "Publisher 2000 to 2010: the pages, with their shapes, pictures and text"},
	{"iwork", iwork.Format, "Pages, Keynote and Numbers: the previews"},
	{"pdf", pdf.Format, "PDF, and Adobe Illustrator files that are compatible with PDF: the pages"},
	{"xps", xps.Format, "XPS and OpenXPS: the pages"},
	{"ps", ps.Format, "PostScript and EPS: the pages, through an interpreter of PostScript"},
	{"emf", emf.Format, "EMF, EMF+ and WMF, also as EMZ and WMZ: the picture"},
	{"latex", latex.Format, "LaTeX and plain TeX: the pages, set by a TeX engine in Go"},
	{"epub", epub.Format, "EPUB 2, EPUB 3 and kepub: the pages, the cover and the metadata"},
	{"mobi", mobi.Format, "MOBI, PRC, AZW, AZW3 and AZW4: the pages, the cover and the metadata"},
	{"fb2", fb2.Format, "FictionBook 2: the pages, the cover and the metadata"},
	{"chm", chm.Format, "Compiled HTML Help: the pages"},
	{"html", html.Format, "HTML and HTMLZ: the pages"},
	{"markdown", markdown.Format, "Markdown, with the extensions of GitHub: the pages"},
	{"text", text.Format, "Plain text and TXTZ: the pages"},
	{"djvu", djvu.Format, "DjVu: the pages and the thumbnails"},
	{"comic", comic.Format, "CBZ and CBT: the pages and the cover"},
	{"psd", psd.Format, "Photoshop: the image and the thumbnail"},
	{"ora", ora.Format, "OpenRaster and Krita: the image and the thumbnail"},
	{"camera", camera.Format, "The RAW files of cameras: the previews"},
}

// Table is src/data/generated/formats.json.
type Table struct {
	// Version is the version of ivy in go.mod.
	Version string   `json:"version"`
	Formats []Format `json:"formats"`
}

// Format is a row of the table.
type Format struct {
	Package string   `json:"package"`
	Name    string   `json:"name"`
	Summary string   `json:"summary"`
	Exts    []string `json:"exts"`
	Mimes   []string `json:"mimes"`
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return errors.New("the program has no build information")
	}
	t := Table{}
	for _, d := range info.Deps {
		if d.Path == "github.com/xo/ivy" {
			t.Version = d.Version
		}
	}
	if t.Version == "" {
		return errors.New("the build information has no github.com/xo/ivy")
	}
	for _, e := range entries {
		t.Formats = append(t.Formats, Format{
			Package: "github.com/xo/ivy/" + e.pkg,
			Name:    e.format.Name,
			Summary: e.summary,
			Exts:    e.format.Exts,
			Mimes:   e.format.Mimes,
		})
	}
	b, err := json.MarshalIndent(t, "", "    ")
	if err != nil {
		return err
	}
	dir := filepath.Join("src", "data", "generated")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "formats.json"), append(b, '\n'), 0o644)
}
