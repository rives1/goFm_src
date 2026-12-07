package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// folderTree makes folders of known recursive sizes (bytes) and two files.
func folderTree(t *testing.T) string {
	d := t.TempDir()
	now := time.Now()
	writeFile(t, filepath.Join(d, "a", "x.bin"), strings.Repeat("a", 10), now)
	writeFile(t, filepath.Join(d, "b", "deep", "y.bin"), strings.Repeat("b", 600), now)
	writeFile(t, filepath.Join(d, "b", "z.bin"), strings.Repeat("b", 400), now) // b = 1000
	writeFile(t, filepath.Join(d, "c", "w.bin"), strings.Repeat("c", 100), now)
	if err := os.Mkdir(filepath.Join(d, "d"), 0o755); err != nil { // empty: 0
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(d, "big.txt"), strings.Repeat("f", 5000), now)
	writeFile(t, filepath.Join(d, "small.txt"), "f", now)
	return d
}

// rowNames lists the panel rows without "..".
func rowNames(p *Panel) string {
	var n []string
	for _, e := range p.entries {
		if !e.isUp {
			n = append(n, e.name)
		}
	}
	return strings.Join(n, ",")
}

func altEv(r rune) *tcell.EventKey { return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModAlt) }

// Sorted by size, every folder is measured and takes its place among the folders;
// the folders stay before the files.
func TestFolderSortBySize(t *testing.T) {
	d := folderTree(t)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	p := fm.left
	ui(func() {
		p.chdir(d, "")
		fm.setActive(p, true)
		if rowNames(p) != "a,b,c,d,big.txt,small.txt" {
			t.Errorf("by name: %s", rowNames(p))
		}
		if len(p.sizes) != 0 {
			t.Error("folders measured while sorted by name")
		}
		fm.keys(altEv('o')) // name → size, largest first
		if p.sortMode != sortSize || p.sortAsc {
			t.Fatalf("mode %d asc %v", p.sortMode, p.sortAsc)
		}
		if len(p.sizes) != 4 {
			t.Errorf("%d folders measured, want 4", len(p.sizes))
		}
	})
	waitUI(t, ui, "folders sorted by size", func() bool { return rowNames(p) == "b,c,a,d,big.txt,small.txt" })
	ui(func() {
		col := func(name string) string {
			for i, e := range p.entries {
				if e.name == name {
					return strings.TrimSpace(p.table.GetCell(i, colSize).Text)
				}
			}
			return "?"
		}
		if col("b") != "1000 B" || col("d") != "0 B" || col("big.txt") != "4.9 KB" {
			t.Errorf("size column: b %q, d %q, big.txt %q", col("b"), col("d"), col("big.txt"))
		}
		fm.keys(altEv('d')) // smallest first: totals are known, sorted at once
		if rowNames(p) != "d,a,c,b,small.txt,big.txt" {
			t.Errorf("ascending: %s", rowNames(p))
		}
		// marking and unmarking keeps the total
		p.table.Select(rowOf(p, "c"), 0)
		p.toggleMark()
		p.table.Select(rowOf(p, "c"), 0)
		p.toggleMark()
		if ds := p.sizes[p.fullPath("c")]; ds == nil || !ds.done || ds.size != 100 {
			t.Error("unmarking dropped the total of a folder while sorted by size")
		}
		fm.keys(altEv('o')) // size → date: unmarked totals forgotten, folders as before
		if p.sortMode != sortDate || len(p.sizes) != 0 {
			t.Errorf("mode %d, %d totals kept", p.sortMode, len(p.sizes))
		}
		if !strings.HasSuffix(strings.TrimSpace(p.table.GetCell(rowOf(p, "b"), colSize).Text), "<DIR>") {
			t.Error("a folder still shows a total when not sorted by size")
		}
	})
}

func rowOf(p *Panel, name string) int {
	for i, e := range p.entries {
		if e.name == name {
			return i
		}
	}
	return -1
}

// While totals arrive the listing is sorted again, and the cursor stays on its item.
func TestResortKeepsCursor(t *testing.T) {
	d := folderTree(t)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	p := fm.left
	ui(func() {
		p.sortMode, p.sortAsc = sortSize, false
		p.resetSizes() // nothing measured yet: folders by name, all "…"
		p.dir = d
		p.load("a")
		for k := range p.sizes { // stop the measurements: the test gives the totals
			p.sizes[k].o.cancel.Store(true)
		}
		if rowNames(p) != "a,b,c,d,big.txt,small.txt" {
			t.Fatalf("not measured: %s", rowNames(p))
		}
		if strings.TrimSpace(p.table.GetCell(rowOf(p, "a"), colSize).Text) != "…" {
			t.Error("a folder being measured shows …")
		}
		for name, size := range map[string]int64{"a": 10, "b": 1000, "c": 100, "d": 0} {
			ds := p.sizes[p.fullPath(name)]
			ds.size, ds.done = size, true
		}
		p.resort()
		if rowNames(p) != "b,c,a,d,big.txt,small.txt" {
			t.Errorf("after the totals: %s", rowNames(p))
		}
		if e := p.current(); e == nil || e.name != "a" {
			t.Errorf("cursor moved to %v", e)
		}
		if !p.entries[0].isUp {
			t.Error(`".." is not first`)
		}
	})
}

// Inside an archive the totals are known at once; drive lists and the flat view
// measure nothing.
func TestFolderSortBySizeArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.zip")
	f, _ := os.Create(path)
	w := zip.NewWriter(f)
	for n, size := range map[string]int{"small/x.txt": 10, "big/y.txt": 900, "big/sub/z.txt": 300, "mid/w.txt": 500, "file.txt": 2000} {
		fw, _ := w.Create(n)
		_, _ = fw.Write([]byte(strings.Repeat("x", size)))
	}
	w.Close()
	f.Close()
	fm := newTestFM(t)
	ui := runUI(t, fm)
	p := fm.left
	ui(func() {
		p.sortMode, p.sortAsc = sortSize, false
		p.openArchive(path)
		if p.arch == nil {
			t.Fatal("archive not opened")
		}
		if rowNames(p) != "big,mid,small,file.txt" {
			t.Errorf("archive by size: %s", rowNames(p))
		}
		p.flat = true
		if p.measuresAll() {
			t.Error("the flat view measures folders")
		}
		p.flat = false
		p.arch, p.dir = nil, ""
		if p.measuresAll() {
			t.Error("the drive list measures folders")
		}
	})
}

// Ctrl+L reads everything again and repaints, from the panels, the tree, the
// operations pane and with a dialog open (there it only repaints).
func TestFullRefresh(t *testing.T) {
	d := folderTree(t)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	p := fm.left
	ui(func() {
		p.chdir(d, "")
		fm.setActive(p, true)
		p.table.Select(rowOf(p, "c"), 0)
		p.toggleMark()
		p.table.Select(rowOf(p, "small.txt"), 0)
	})
	waitUI(t, ui, "marked folder measured", func() bool { ds := p.sizes[p.fullPath("c")]; return ds != nil && ds.done })
	writeFile(t, filepath.Join(d, "c", "more.bin"), strings.Repeat("m", 50), time.Now())
	writeFile(t, filepath.Join(d, "new.txt"), "n", time.Now())
	ui(func() {
		old := p.sizes[p.fullPath("c")]
		p.diskAt = time.Now()
		fm.keys(ctrlKey('L'))
		if !strings.Contains(fm.notice, "Refreshed") {
			t.Errorf("notice %q", fm.notice)
		}
		if p.sizes[p.fullPath("c")] == old {
			t.Error("the marked folder is not measured again")
		}
		if rowOf(p, "new.txt") < 0 {
			t.Error("the new file is not listed")
		}
		if !p.marked["c"] || p.current().name != "small.txt" {
			t.Error("marks or cursor lost")
		}
	})
	waitUI(t, ui, "folder measured again", func() bool { ds := p.sizes[p.fullPath("c")]; return ds != nil && ds.done && ds.size == 150 })
	// with a dialog open: only a repaint, the dialog stays
	ui(func() {
		fm.showMessage("Test", "text")
		fm.notice = ""
		fm.keys(ctrlKey('L'))
		if len(fm.modals) != 1 || fm.notice != "" {
			t.Errorf("dialog: %d dialogs, notice %q", len(fm.modals), fm.notice)
		}
		closeAll(fm)
	})
	// from the tree
	ui(func() {
		fm.setActive(fm.left, true)
		fm.toggleTree()
		if fm.tree == nil {
			t.Skip("tree not available here")
		}
		fm.keys(ctrlKey('L'))
		if fm.tree == nil || !strings.Contains(fm.notice, "Refreshed") {
			t.Errorf("tree: open %v, notice %q", fm.tree != nil, fm.notice)
		}
		fm.toggleTree()
	})
}

func TestFullRefreshFromPane(t *testing.T) {
	if !paneGlobalKey(ctrlKey('W')) {
		t.Fatal("paneGlobalKey")
	}
	fm := newTestFM(t)
	src, dst := t.TempDir(), t.TempDir()
	fill(t, src, 4)
	gate := make(chan struct{})
	orig := copyOneFile
	copyOneFile = func(o *opCtx, s, d string, fi os.FileInfo) error { <-gate; return orig(o, s, d, fi) }
	t.Cleanup(func() { copyOneFile = orig })
	ui := runUI(t, fm)
	ui(func() {
		fm.left.chdir(src, "")
		fm.right.chdir(dst, "")
		fm.setActive(fm.left, true)
		fm.keys(ctrlKey('A'))
		fm.keys(key(tcell.KeyF5, 0, 0))
		fm.keys(key(tcell.KeyF8, 0, 0))
		if !fm.queueHasFocus() {
			t.Fatal("F8")
		}
		fm.keys(ctrlKey('L'))
		if !strings.Contains(fm.notice, "Refreshed") || len(fm.queue.jobs) != 1 {
			t.Errorf("pane: notice %q, %d jobs", fm.notice, len(fm.queue.jobs))
		}
	})
	close(gate)
	waitUI(t, ui, "copy done", func() bool { return len(fm.queue.jobs) == 0 })
}

func TestKeysV122(t *testing.T) {
	if !strings.Contains(helpText(), "Ctrl+L") {
		t.Error("Ctrl+L missing from the summary")
	}
	found := false
	for _, it := range keybarItems {
		if it.key == "Ctrl+L" && it.label == "Refresh" {
			found = true
		}
	}
	if !found {
		t.Error("Ctrl+L missing from the key bar")
	}
}
