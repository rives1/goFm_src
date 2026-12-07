package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestDiskParts(t *testing.T) {
	if onWindows {
		for path, want := range map[string]string{
			`C:\Users\me\docs`: `C:\|C:\Users|C:\Users\me|C:\Users\me\docs`,
			`C:\`:              `C:\`,
			`\\srv\share\a\b`:  `\\srv|\\srv\share|\\srv\share\a|\\srv\share\a\b`,
			`D:\x`:             `D:\|D:\x`,
		} {
			var got []string
			for _, p := range diskParts(path) {
				got = append(got, p.dir)
			}
			if strings.Join(got, "|") != want {
				t.Errorf("%s: %v", path, got)
			}
		}
		return
	}
	parts := diskParts("/home/me/docs")
	var got []string
	for _, p := range parts {
		got = append(got, p.dir+"@"+string([]rune("/home/me/docs")[p.start:p.end])+">"+p.sel)
	}
	if strings.Join(got, " ") != "/@/>home /home@home/>me /home/me@me/>docs /home/me/docs@docs>" {
		t.Errorf("parts %v", got)
	}
	if len(diskParts("/")) != 1 {
		t.Error("root")
	}
}

// drawFM lays out and draws the whole interface on a simulation screen.
func drawFM(t *testing.T, fm *FM, w, h int) tcell.SimulationScreen {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(w, h)
	fm.pages.SetRect(0, 0, w, h)
	fm.pages.Draw(s)
	fm.pages.Draw(s) // the second frame uses the widths found by the first
	return s
}

// colOf is the screen column of the first rune of text in row y.
func colOf(t *testing.T, s tcell.SimulationScreen, y int, text string) int {
	w, _ := s.Size()
	var row []rune
	for x := 0; x < w; x++ {
		r, _, _, _ := s.GetContent(x, y)
		row = append(row, r)
	}
	i := strings.Index(string(row), text)
	if i < 0 {
		t.Fatalf("%q not in row %d: %q", text, y, string(row))
	}
	return len([]rune(string(row)[:i]))
}

func clickTitle(fm *FM, p *Panel, x int) {
	_, y, _, _ := p.table.GetRect()
	ev := tcell.NewEventMouse(x, y, tcell.Button1, 0)
	p.table.MouseHandler()(tview.MouseLeftClick, ev, func(tview.Primitive) {})
}

// v1.27: a click on a folder of the path moves the panel there, with the cursor on
// the folder it came from; the current folder and the brackets do nothing; the "…"
// of a cut path opens Go to.
func TestTitleClick(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "alfa", "beta", "gamma")
	writeFile(t, filepath.Join(deep, "f.txt"), "x", time.Now())
	fm := newTestFM(t)
	p := fm.left
	p.chdir(deep, "")
	s := drawFM(t, fm, 400, 20)
	clickTitle(fm, p, colOf(t, s, 0, "gamma")+1) // the current folder
	if p.dir != deep {
		t.Fatalf("click on the current folder moved to %s", p.dir)
	}
	clickTitle(fm, p, colOf(t, s, 0, "[sort")+2)
	if p.dir != deep {
		t.Fatal("click on the brackets moved the panel")
	}
	clickTitle(fm, p, colOf(t, s, 0, "alfa")+2)
	if p.dir != filepath.Join(root, "alfa") || p.current().name != "beta" {
		t.Fatalf("click on alfa: %s, cursor %v", p.dir, p.current().name)
	}
	// the right panel: a click there activates it too
	fm.right.chdir(deep, "")
	s = drawFM(t, fm, 400, 20)
	fm.setActive(fm.left, true)
	clickTitle(fm, fm.right, colOf(t, s, 0, "beta"+string(filepath.Separator))+1)
	if fm.right.dir != filepath.Join(root, "alfa", "beta") || fm.right.current().name != "gamma" {
		t.Errorf("right panel: %s", fm.right.dir)
	}
	// a cut path: "…" opens Go to with the folder of the panel
	p.chdir(deep, "")
	s = drawFM(t, fm, 70, 20) // narrow: the path is cut
	if p.titleCut == 0 {
		t.Fatal("the path is not cut at this width")
	}
	clickTitle(fm, p, colOf(t, s, 0, "…"))
	if len(fm.modals) != 1 {
		t.Fatal("no Go to dialog")
	}
	in := fm.focus[fm.modals[0]].(*tview.Form).GetFormItem(0).(*tview.InputField)
	if in.GetText() != deep {
		t.Errorf("Go to proposes %q", in.GetText())
	}
	closeAll(fm)
	// with the path cut, the visible folders still work
	clickTitle(fm, p, colOf(t, s, 0, "beta")+1)
	if p.dir != filepath.Join(root, "alfa", "beta") {
		t.Errorf("cut path, click on beta: %s", p.dir)
	}
}

// Inside an archive: inner folders, the archive (its root), the folder that contains it.
func TestTitleClickArchive(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "store")
	path := filepath.Join(dir, "pack.zip")
	_ = os.MkdirAll(dir, 0o755)
	f, _ := os.Create(path)
	w := zip.NewWriter(f)
	for _, n := range []string{"docs/old/x.txt", "top.txt"} {
		fw, _ := w.Create(n)
		_, _ = fw.Write([]byte("x"))
	}
	w.Close()
	f.Close()
	fm := newTestFM(t)
	p := fm.left
	p.chdir(dir, "pack.zip")
	p.openArchive(path)
	p.arch.inner = "docs/old"
	_ = p.load("")
	s := drawFM(t, fm, 400, 20)
	clickTitle(fm, p, colOf(t, s, 0, "docs")+1)
	if p.arch == nil || p.arch.inner != "docs" || p.current().name != "old" {
		t.Fatalf("inner folder: %+v", p.arch)
	}
	s = drawFM(t, fm, 400, 20)
	clickTitle(fm, p, colOf(t, s, 0, "pack.zip")+2)
	if p.arch == nil || p.arch.inner != "" || p.current().name != "docs" {
		t.Fatalf("archive root: %+v", p.arch)
	}
	s = drawFM(t, fm, 400, 20)
	clickTitle(fm, p, colOf(t, s, 0, "store")+1)
	if p.arch != nil || p.dir != dir || p.current().name != "pack.zip" {
		t.Errorf("folder of the archive: %s, arch %v", p.dir, p.arch != nil)
	}
}

func mouse(fm *FM, action tview.MouseAction, x, y int) {
	fm.panelsBox.MouseHandler()(action, tcell.NewEventMouse(x, y, tcell.Button1, 0), func(tview.Primitive) {})
}

// v1.27: the divider is dragged with the mouse, stops at the minimum width, and a
// double click puts it back in the middle; the width survives Ctrl+U and the tree.
func TestSplitDrag(t *testing.T) {
	fm := newTestFM(t)
	drawFM(t, fm, 120, 20)
	_, _, lw, _ := fm.left.table.GetRect()
	rx, _, _, _ := fm.right.table.GetRect()
	if lw != 60 || rx != 60 {
		t.Fatalf("start: left %d, right from %d", lw, rx)
	}
	mouse(fm, tview.MouseLeftDown, rx, 5)
	mouse(fm, tview.MouseMove, 45, 6)
	mouse(fm, tview.MouseMove, 40, 6)
	mouse(fm, tview.MouseLeftUp, 40, 6)
	drawFM(t, fm, 120, 20)
	if _, _, lw, _ = fm.left.table.GetRect(); lw != 40 {
		t.Errorf("after the drag: left width %d, want 40", lw)
	}
	// the window grows: the proportion is kept
	drawFM(t, fm, 240, 20)
	if _, _, lw, _ = fm.left.table.GetRect(); lw != 80 {
		t.Errorf("wider window: left width %d, want 80", lw)
	}
	drawFM(t, fm, 120, 20)
	// too far: stops at the minimum width, on both sides
	mouse(fm, tview.MouseLeftDown, 40, 5)
	mouse(fm, tview.MouseMove, 3, 5)
	mouse(fm, tview.MouseLeftUp, 3, 5)
	drawFM(t, fm, 120, 20)
	if _, _, lw, _ = fm.left.table.GetRect(); lw != splitMinWidth {
		t.Errorf("minimum on the left: %d", lw)
	}
	mouse(fm, tview.MouseLeftDown, splitMinWidth, 5)
	mouse(fm, tview.MouseMove, 118, 5)
	mouse(fm, tview.MouseLeftUp, 118, 5)
	drawFM(t, fm, 120, 20)
	if _, _, rw, _ := fm.right.table.GetRect(); rw != splitMinWidth {
		t.Errorf("minimum on the right: %d", rw)
	}
	// Ctrl+U and the tree keep the divider where it is
	_, _, lw, _ = fm.left.table.GetRect()
	fm.setActive(fm.left, true)
	fm.keys(ctrlKey('U'))
	drawFM(t, fm, 120, 20)
	if _, _, w, _ := fm.left.table.GetRect(); w != lw {
		t.Errorf("Ctrl+U: left width %d, want %d", w, lw)
	}
	// double click: back to the middle
	rx, _, _, _ = fm.right.table.GetRect()
	mouse(fm, tview.MouseLeftDoubleClick, rx, 5)
	drawFM(t, fm, 120, 20)
	if _, _, w, _ := fm.left.table.GetRect(); w != 60 {
		t.Errorf("double click: left width %d", w)
	}
}

// The right border of the left panel is the divider only without a scroll bar; with
// one, it stays the scroll bar.
func TestSplitHandleAndScrollbar(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 60; i++ {
		writeFile(t, filepath.Join(root, "many", strings.Repeat("f", 1)+string(rune('A'+i%26))+string(rune('a'+i/26))+".txt"), "x", time.Now())
	}
	fm := newTestFM(t)
	fm.left.chdir(root, "")
	drawFM(t, fm, 120, 20)
	if !fm.panelsBox.onDivider(59, 5) || !fm.panelsBox.onDivider(60, 5) || fm.panelsBox.onDivider(30, 5) {
		t.Error("handle without a scroll bar")
	}
	fm.left.chdir(filepath.Join(root, "many"), "")
	drawFM(t, fm, 120, 20)
	if fm.panelsBox.onDivider(59, 5) || !fm.panelsBox.onDivider(60, 5) {
		t.Error("with a scroll bar the left panel's border must stay the scroll bar")
	}
}
