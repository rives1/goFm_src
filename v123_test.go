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

func altArrow(k tcell.Key) *tcell.EventKey { return tcell.NewEventKey(k, 0, tcell.ModAlt) }

// histDirs makes folders a, b, c, d with two files each.
func histDirs(t *testing.T) string {
	root := t.TempDir()
	for _, d := range []string{"a", "b", "c", "d"} {
		writeFile(t, filepath.Join(root, d, "one.txt"), "1", time.Now())
		writeFile(t, filepath.Join(root, d, "two.txt"), "2", time.Now())
	}
	return root
}

func histDisplay(p *Panel) string {
	var s []string
	for i, h := range p.hist {
		n := filepath.Base(h.display())
		if i == p.histPos {
			n = "[" + n + "]"
		}
		s = append(s, n)
	}
	return strings.Join(s, " ")
}

// Alt+← and Alt+→ move in the panel's history; the cursor comes back to the item it
// was on; the ends give a notice.
func TestHistoryBackForward(t *testing.T) {
	root := histDirs(t)
	fm := newTestFM(t)
	p := fm.left
	fm.setActive(p, true)
	start := filepath.Base(p.dir)
	for _, d := range []string{"a", "b", "c"} {
		p.chdir(filepath.Join(root, d), "")
		if d == "b" {
			p.table.Select(rowOf(p, "two.txt"), 0) // cursor on two.txt when leaving b
		}
	}
	if got := histDisplay(p); got != start+" a b [c]" {
		t.Fatalf("history %q", got)
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if filepath.Base(p.dir) != "b" || p.current().name != "two.txt" {
		t.Errorf("back: %s, cursor %v", p.dir, p.current().name)
	}
	fm.keys(altArrow(tcell.KeyLeft))
	fm.keys(altArrow(tcell.KeyLeft))
	if filepath.Base(p.dir) != start {
		t.Errorf("back to the start: %s", p.dir)
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if !strings.Contains(fm.notice, "no previous folder") {
		t.Errorf("at the start: notice %q", fm.notice)
	}
	for i := 0; i < 3; i++ {
		fm.keys(altArrow(tcell.KeyRight))
	}
	if filepath.Base(p.dir) != "c" || histDisplay(p) != start+" a b [c]" {
		t.Errorf("forward: %s, %s", p.dir, histDisplay(p))
	}
	fm.keys(altArrow(tcell.KeyRight))
	if !strings.Contains(fm.notice, "no next folder") {
		t.Errorf("at the end: notice %q", fm.notice)
	}
	// re-reads, the flat view and the same folder again add nothing
	p.reload()
	p.chdir(p.dir, "")
	if histDisplay(p) != start+" a b [c]" {
		t.Errorf("re-read added an entry: %s", histDisplay(p))
	}
	// a new move after going back drops the folders ahead
	fm.keys(altArrow(tcell.KeyLeft)) // b
	p.chdir(filepath.Join(root, "d"), "")
	if histDisplay(p) != start+" a b [d]" {
		t.Errorf("after a new move: %s", histDisplay(p))
	}
	// the other panel has its own history
	if len(fm.right.hist) != 1 {
		t.Errorf("right panel history: %d entries", len(fm.right.hist))
	}
}

// A folder that no longer exists: message, removed from the history, the panel stays.
func TestHistoryMissingFolder(t *testing.T) {
	root := histDirs(t)
	fm := newTestFM(t)
	p := fm.left
	fm.setActive(p, true)
	for _, d := range []string{"a", "b", "c"} {
		p.chdir(filepath.Join(root, d), "")
	}
	if err := os.RemoveAll(filepath.Join(root, "b")); err != nil {
		t.Fatal(err)
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if len(fm.modals) != 1 {
		t.Fatal("no message for a folder that no longer exists")
	}
	m := fm.focus[fm.modals[0]]
	msg := strings.Join(strings.Fields(simText(screenOf(t, m, 200, 20))), " ")
	if !strings.Contains(msg, "It no longer exists") || !strings.Contains(msg, "removed from the history") || !strings.Contains(msg, "History") {
		t.Errorf("message %q", msg)
	}
	closeAll(fm)
	if filepath.Base(p.dir) != "c" {
		t.Errorf("the panel moved: %s", p.dir)
	}
	if strings.Contains(histDisplay(p), " b ") {
		t.Errorf("b still in the history: %s", histDisplay(p))
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if filepath.Base(p.dir) != "a" || len(fm.modals) != 0 {
		t.Errorf("second Alt+←: %s, %d dialogs", p.dir, len(fm.modals))
	}
}

// Folders inside an archive are in the history too; the archive is opened again.
func TestHistoryArchive(t *testing.T) {
	root := histDirs(t)
	path := filepath.Join(root, "a", "pack.zip")
	f, _ := os.Create(path)
	w := zip.NewWriter(f)
	for _, n := range []string{"docs/x.txt", "docs/y.txt", "top.txt"} {
		fw, _ := w.Create(n)
		_, _ = fw.Write([]byte("x"))
	}
	w.Close()
	f.Close()
	fm := newTestFM(t)
	p := fm.left
	fm.setActive(p, true)
	p.chdir(filepath.Join(root, "a"), "pack.zip")
	p.openArchive(path)
	p.table.Select(rowOf(p, "docs"), 0)
	p.enterDir() // docs inside the archive
	p.table.Select(rowOf(p, "y.txt"), 0)
	p.chdir(filepath.Join(root, "c"), "")
	if p.arch != nil {
		t.Fatal("still in the archive")
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if p.arch == nil || p.arch.inner != "docs" || p.current().name != "y.txt" {
		t.Fatalf("back into the archive: arch %v, cursor %v", p.arch != nil, p.current().name)
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if p.arch == nil || p.arch.inner != "" {
		t.Error("archive root")
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if p.arch != nil || filepath.Base(p.dir) != "a" || p.current().name != "pack.zip" {
		t.Errorf("folder of the archive: %s, cursor %v", p.dir, p.current().name)
	}
	// the archive is gone: message and removal
	fm.keys(altArrow(tcell.KeyRight)) // archive root
	p.chdir(filepath.Join(root, "d"), "")
	_ = os.Remove(path)
	fm.keys(altArrow(tcell.KeyLeft))
	if len(fm.modals) != 1 || p.arch != nil || filepath.Base(p.dir) != "d" {
		t.Errorf("missing archive: %d dialogs, dir %s", len(fm.modals), p.dir)
	}
}

func TestHistoryLimitAndSwap(t *testing.T) {
	root := t.TempDir()
	fm := newTestFM(t)
	p := fm.left
	for i := 0; i < histMax+20; i++ {
		d := filepath.Join(root, "d"+strings.Repeat("x", i%3)+string(rune('a'+i%26))+string(rune('a'+i/26)))
		_ = os.MkdirAll(d, 0o755)
		p.chdir(d, "")
	}
	if len(p.hist) != histMax || p.histPos != histMax-1 {
		t.Errorf("%d entries, position %d", len(p.hist), p.histPos)
	}
	left := histDisplay(fm.left)
	fm.setActive(fm.left, true)
	fm.keys(ctrlKey('U')) // the histories travel with the panels
	if histDisplay(fm.right) != left {
		t.Error("the history did not travel with the panel")
	}
}

// In the tree Alt+←/→ do nothing (the history is for the panels); the help lists them.
func TestHistoryKeys(t *testing.T) {
	fm := newTestFM(t)
	fm.setActive(fm.left, true)
	fm.toggleTree()
	if fm.tree == nil {
		t.Skip("tree not available here")
	}
	fm.keys(altArrow(tcell.KeyLeft))
	if fm.tree == nil || fm.notice != treeOnlyNotice {
		t.Errorf("tree: open %v, notice %q", fm.tree != nil, fm.notice)
	}
	fm.toggleTree()
	if !strings.Contains(helpText(), "Alt+← / Alt+→") {
		t.Error("help")
	}
}

// v1.23: the quick search in the flat view matches the file name first, then the
// whole relative path, as before.
func TestJumpToFlatBase(t *testing.T) {
	p := newPanel(nil, "")
	sep := string(filepath.Separator)
	p.entries = []entry{{name: "Sub" + sep + "Alpha.txt"}, {name: "Readme" + sep + "Notes.TXT"}, {name: "Other" + sep + "readme.md"}}
	p.flat = true
	p.render()
	for q, want := range map[string]int{"read": 2, "not": 1, "sub": 0, "alp": 0, "zzz": -1} {
		p.table.Select(0, 0)
		ok := p.jumpTo(q)
		if row, _ := p.table.GetSelection(); (want < 0 && ok) || (want >= 0 && row != want) {
			t.Errorf("%q: row %d ok %v, want %d", q, row, ok, want)
		}
	}
}

// simText is the text of a simulation screen, row by row.
func simText(s tcell.SimulationScreen) string {
	w, h := s.Size()
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, _, _, _ := s.GetContent(x, y)
			b.WriteRune(r)
		}
		b.WriteRune('\n')
	}
	return b.String()
}
