package main

// Benchmarks (v1.17): the costs that grow with the size of a listing (sort, render,
// totals drawn at every frame) and the preparation of a copy into an existing tree
// (reading the folders, finding the files that already exist).
//
//   go test -run XXX -bench . -benchmem

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// bigListing is a flat-view-like listing of n files in nested folders.
func bigListing(n int) []entry {
	out := make([]entry, n)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
	exts := []string{".go", ".txt", ".PDF", ".jpg", ".zip", ".exe", ".md", ".bin"}
	for i := range out {
		out[i] = entry{name: fmt.Sprintf("Dir%03d%cSub%02d%cFile_%06d%s", i%997, filepath.Separator, i%31, filepath.Separator, (i*7919)%n, exts[i%len(exts)]),
			size: int64(i * 37 % 100000), mod: t0.Add(time.Duration(i*13%86400) * time.Second)}
	}
	return out
}

func BenchmarkSortEntries200k(b *testing.B) {
	base := bigListing(200_000)
	p := &Panel{}
	for _, mode := range []int{sortName, sortSize} {
		b.Run(sortLabels[mode], func(b *testing.B) {
			p.sortMode, p.sortAsc = mode, defaultAsc(mode)
			for i := 0; i < b.N; i++ {
				list := append([]entry(nil), base...)
				p.sortEntries(list)
			}
		})
	}
}

func benchPanel(b *testing.B, n, marked int) *Panel {
	b.Helper()
	p := newPanel(nil, "")
	p.entries = bigListing(n)
	p.width = 80
	for i := 0; i < marked; i++ {
		p.marked[p.entries[i*(n/marked)].name] = true
	}
	return p
}

func BenchmarkRender20k(b *testing.B) {
	p := benchPanel(b, 20_000, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.render()
	}
}

// One frame of a panel: the table, the totals on the borders, the scroll bar.
func BenchmarkDrawFrame200k(b *testing.B) {
	p := benchPanel(b, 200_000, 1000)
	p.render()
	s := tcell.NewSimulationScreen("UTF-8")
	_ = s.Init()
	s.SetSize(100, 40)
	p.table.SetRect(0, 0, 100, 40)
	p.table.Draw(s) // the first frame adapts the rows to the width
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.table.Draw(s)
	}
}

// copyFixture: a source tree of dirs×files files and a destination holding a copy of
// half of them, as for F5 into an existing folder.
func copyFixture(b *testing.B, dirs, files int) []copyPair {
	b.Helper()
	root := b.TempDir()
	src, dst := filepath.Join(root, "src", "data"), filepath.Join(root, "dst", "data")
	for d := 0; d < dirs; d++ {
		for _, base := range []string{src, dst} {
			_ = os.MkdirAll(filepath.Join(base, fmt.Sprintf("d%03d", d)), 0o755)
		}
		for f := 0; f < files; f++ {
			name := filepath.Join(fmt.Sprintf("d%03d", d), fmt.Sprintf("f%04d.txt", f))
			_ = os.WriteFile(filepath.Join(src, name), []byte("x"), 0o644)
			if f%2 == 0 {
				_ = os.WriteFile(filepath.Join(dst, name), []byte("y"), 0o644)
			}
		}
	}
	return []copyPair{{from: src, to: dst}}
}

// The preparation of F5/F6 before the first byte is copied.
func BenchmarkPrepareCopy(b *testing.B) {
	pairs := copyFixture(b, 50, 200) // 10 000 files, 5 000 already at the destination
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		o := &opCtx{}
		prepareCopy(o, pairs, false)
	}
}

// prepareCopy is what F5/F6 do before copying (v1.17: one scan).
func prepareCopy(o *opCtx, pairs []copyPair, move bool) int {
	return len(o.scan(pairs, move).conflicts)
}

// Quick search in a flat view of 200 000 files (v1.23): a letter that matches near
// the end of the listing, so every file name is looked at.
func BenchmarkJumpToFlat200k(b *testing.B) {
	p := benchPanel(b, 200_000, 0)
	p.flat = true
	p.render()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.jumpTo("zzz") // no match: both passes over every entry
	}
}

// Copy of 200 small files with the portable copy (v1.23): allocations per file.
func BenchmarkCopySmallFiles(b *testing.B) {
	src := b.TempDir()
	for i := 0; i < 200; i++ {
		if err := os.WriteFile(filepath.Join(src, fmt.Sprintf("f%03d.txt", i)), make([]byte, 4096), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	des, _ := os.ReadDir(src)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dst := b.TempDir()
		o := &opCtx{}
		for _, de := range des {
			fi, _ := de.Info()
			if err := copyFileGo(o, filepath.Join(src, de.Name()), filepath.Join(dst, de.Name()), fi); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// A mark in a flat view of 200 000 files and the frame after it (v1.24): what one
// press of Space or Ins costs, render plus drawing.
func BenchmarkMarkAndDraw200k(b *testing.B) {
	p := benchPanel(b, 200_000, 0)
	p.flat = true
	p.render()
	s := tcell.NewSimulationScreen("UTF-8")
	_ = s.Init()
	s.SetSize(100, 40)
	p.table.SetRect(0, 0, 100, 40)
	p.table.Draw(s)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		name := p.entries[i%len(p.entries)].name
		if p.marked[name] {
			delete(p.marked, name)
		} else {
			p.marked[name] = true
		}
		p.render()
		p.table.Draw(s)
	}
}

// benchTree makes folders×files small files (for the v1.25 benchmarks).
func benchTree(b *testing.B, folders, files int) string {
	root := b.TempDir()
	for d := 0; d < folders; d++ {
		dir := filepath.Join(root, fmt.Sprintf("d%03d", d/20), fmt.Sprintf("s%03d", d))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		for f := 0; f < files; f++ {
			body := make([]byte, 2048)
			if f%50 == 0 {
				copy(body[1000:], "needle")
			}
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%03d.txt", f)), body, 0o644); err != nil {
				b.Fatal(err)
			}
		}
	}
	return root
}

// Flat view of 200 folders × 50 files (v1.25).
func BenchmarkFlatScan10k(b *testing.B) {
	root := benchTree(b, 200, 50)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if list, _ := (&opCtx{}).flatScan(root, false); len(list) != 10_000 {
			b.Fatal(len(list))
		}
	}
}

// Search for a text in 200 folders × 50 files (v1.25).
func BenchmarkSearchContent10k(b *testing.B) {
	root := benchTree(b, 200, 50)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if hits := (&opCtx{}).search(root, "", "needle", false, 2000); len(hits) != 200 {
			b.Fatal(len(hits))
		}
	}
}

// bigZip is a ZIP of 200 000 empty files in 200 × 10 folders, made once (v1.26).
var bigZipPath string

func bigZip(b *testing.B) string {
	if bigZipPath != "" {
		return bigZipPath
	}
	dir, err := os.MkdirTemp("", "gofm-bigzip")
	if err != nil {
		b.Fatal(err)
	}
	p := filepath.Join(dir, "big.zip")
	f, _ := os.Create(p)
	w := zip.NewWriter(f)
	for i := 0; i < 200_000; i++ {
		h := &zip.FileHeader{Name: fmt.Sprintf("top%03d/sub%02d/file%06d.txt", i%200, (i/200)%10, i), Method: zip.Store}
		if _, err := w.CreateHeader(h); err != nil {
			b.Fatal(err)
		}
	}
	w.Close()
	f.Close()
	bigZipPath = p
	return p
}

// benchArchPanel is the left panel of a real FM on the folder of the archive.
func benchArchPanel(b *testing.B, path string) *Panel {
	b.Setenv("GOFM_STATE", filepath.Join(b.TempDir(), "state.json"))
	fm := newFM(filepath.Dir(path), filepath.Dir(path), savedState{})
	b.Cleanup(fm.watch.close)
	return fm.left
}

// Opening a ZIP of 200 000 entries and listing its root (v1.26).
func BenchmarkArchOpen200k(b *testing.B) {
	path := bigZip(b)
	b.ResetTimer()
	p := benchArchPanel(b, path)
	for i := 0; i < b.N; i++ {
		p.openArchive(path)
		p.closeArchive()
	}
}

// One step inside the archive: from the root into a folder and into a subfolder.
func BenchmarkArchNavigate200k(b *testing.B) {
	path := bigZip(b)
	p := benchArchPanel(b, path)
	p.openArchive(path)
	defer p.closeArchive()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.arch.inner = "top007"
		_ = p.load("")
		p.arch.inner = "top007/sub03"
		_ = p.load("")
	}
}

// The root of the archive sorted by size: the 200 folders are measured (v1.22).
func BenchmarkArchSizeSort200k(b *testing.B) {
	path := bigZip(b)
	p := benchArchPanel(b, path)
	p.openArchive(path)
	defer p.closeArchive()
	p.sortMode, p.sortAsc = sortSize, false
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.resetSizes()
		_ = p.load("")
	}
}

// Choosing the entries to extract when the 200 top folders of the archive are marked
// (v1.26): the filter of extractSelected over 200 000 names.
func BenchmarkExtractPick200k(b *testing.B) {
	path := bigZip(b)
	all, closer, err := openArchive(path)
	if err != nil {
		b.Fatal(err)
	}
	defer closer.Close()
	var items []string
	for i := 0; i < 200; i++ {
		items = append(items, fmt.Sprintf("top%03d", i))
	}
	pick := selectionPicker(items)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n := 0
		for _, e := range all {
			if _, ok := pick(cleanArchName(e.name)); ok {
				n++
			}
		}
		if n != 200_000 {
			b.Fatal(n)
		}
	}
}
