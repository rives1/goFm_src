package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// memClipboard is a fake Windows clipboard for the tests (TestMain).
type memClipboard struct {
	paths  []string
	cut    bool
	n      uint32
	txt    string
	setErr error // setFiles fails with it
	getErr error // files fails with it
}

func (c *memClipboard) setFiles(paths []string, cut bool) error {
	if c.setErr != nil {
		return c.setErr
	}
	c.paths, c.cut, c.txt = append([]string(nil), paths...), cut, ""
	c.n++
	return nil
}

func (c *memClipboard) files() ([]string, bool, error) {
	if c.getErr != nil {
		return nil, false, c.getErr
	}
	return c.paths, c.cut, nil
}

func (c *memClipboard) seq() uint32 { return c.n }

func (c *memClipboard) clear(s uint32) {
	if s == c.n {
		c.paths, c.cut = nil, false
		c.n++
	}
}

// copyText is "something else copied", e.g. text in another program.
func (c *memClipboard) copyText() { c.paths, c.cut = nil, false; c.n++ }

func (c *memClipboard) setText(s string) error {
	if c.setErr != nil {
		return c.setErr
	}
	c.paths, c.cut, c.txt = nil, false, s
	c.n++
	return nil
}

func (c *memClipboard) text() (string, error) {
	if c.getErr != nil {
		return "", c.getErr
	}
	return c.txt, nil
}

// withClip gives the test a new fake clipboard (or none) and restores the previous one.
func withClip(t *testing.T, c osClipboard) {
	t.Helper()
	old := sysClip
	sysClip = c
	t.Cleanup(func() { sysClip = old })
}

func TestDropFilesFormat(t *testing.T) {
	in := []string{`C:\Dati\a b.txt`, `\\srv\share\città ✓\x`, `D:\`}
	b := encodeDropFiles(in)
	if b[0] != dropFilesHeader || b[16] != 1 {
		t.Fatalf("header % x", b[:20])
	}
	if got := decodeDropFiles(b); strings.Join(got, "|") != strings.Join(in, "|") {
		t.Fatalf("round trip: %q", got)
	}
	// ANSI list (fWide = 0), as old programs write it
	ansi := make([]byte, dropFilesHeader)
	ansi[0] = dropFilesHeader
	ansi = append(ansi, []byte("C:\\a.txt\x00C:\\b\x00\x00")...)
	if got := decodeDropFiles(ansi); len(got) != 2 || got[0] != `C:\a.txt` || got[1] != `C:\b` {
		t.Fatalf("ansi: %q", got)
	}
	for _, bad := range [][]byte{nil, make([]byte, 10), {200, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0}} {
		if got := decodeDropFiles(bad); got != nil {
			t.Errorf("invalid data → %q", got)
		}
	}
}

// Ctrl+C / Ctrl+X / Ctrl+V: the items go to Windows' clipboard (the fake one) and are
// pasted from it; cut items are moved once and the clipboard is emptied.
func TestCtrlCXV(t *testing.T) {
	clip := &memClipboard{}
	withClip(t, clip)
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(src, "a.txt"), "A", time.Now())
	writeFile(t, filepath.Join(src, "b.txt"), "B", time.Now())
	fm := newTestFM(t)
	ui := runUI(t, fm)
	ui(func() {
		fm.left.chdir(src, "")
		fm.right.chdir(dst, "")
		fm.setActive(fm.left, true)
		fm.keys(ctrlKey('V'))
		if !strings.Contains(fm.notice, "Nothing to paste: copy with Ctrl+C") {
			t.Errorf("empty: %q", fm.notice)
		}
		fm.left.jumpTo("a.txt")
		fm.keys(ctrlKey('C'))
		if clip.cut || len(clip.paths) != 1 || clip.paths[0] != filepath.Join(src, "a.txt") {
			t.Fatalf("Ctrl+C: %+v", clip)
		}
		if !strings.Contains(fm.notice, "copied — Ctrl+V") || !strings.Contains(fm.notice, "Explorer") {
			t.Errorf("Ctrl+C notice: %q", fm.notice)
		}
		fm.setActive(fm.right, true)
		fm.keys(ctrlKey('V'))
	})
	waitUI(t, ui, "copy pasted", func() bool {
		return exists(filepath.Join(dst, "a.txt")) && len(fm.modals) == 0 && len(fm.queue.jobs) == 0
	})
	ui(func() {
		if len(clip.paths) != 1 || !exists(filepath.Join(src, "a.txt")) {
			t.Fatal("copy: clipboard emptied or source removed")
		}
		fm.setActive(fm.left, true)
		fm.left.jumpTo("b.txt")
		fm.keys(ctrlKey('X'))
		if !clip.cut || !strings.Contains(fm.notice, "cut — Ctrl+V moves") {
			t.Fatalf("Ctrl+X: %+v %q", clip, fm.notice)
		}
		fm.setActive(fm.right, true)
		fm.keys(ctrlKey('V'))
	})
	waitUI(t, ui, "cut pasted", func() bool {
		return exists(filepath.Join(dst, "b.txt")) && !exists(filepath.Join(src, "b.txt")) && len(fm.queue.jobs) == 0
	})
	ui(func() {
		if clip.paths != nil || fm.clip != nil {
			t.Errorf("after the cut: %+v %+v", clip, fm.clip)
		}
	})
}

// Files copied or cut in Explorer are pasted by gofm.
func TestPasteFromExplorer(t *testing.T) {
	clip := &memClipboard{}
	withClip(t, clip)
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(src, "x.txt"), "X", time.Now())
	writeFile(t, filepath.Join(src, "d", "y.txt"), "Y", time.Now())
	fm := newTestFM(t)
	ui := runUI(t, fm)
	ui(func() {
		fm.left.chdir(dst, "")
		fm.setActive(fm.left, true)
		_ = clip.setFiles([]string{filepath.Join(src, "x.txt")}, false) // Explorer's copy
		fm.keys(ctrlKey('P'))                                           // Ctrl+P too
	})
	waitUI(t, ui, "Explorer copy pasted", func() bool {
		return exists(filepath.Join(dst, "x.txt")) && len(fm.queue.jobs) == 0
	})
	ui(func() {
		if !exists(filepath.Join(src, "x.txt")) || len(clip.paths) != 1 {
			t.Fatal("copy from Explorer: source or clipboard gone")
		}
		_ = clip.setFiles([]string{filepath.Join(src, "d")}, true) // Explorer's cut
		fm.keys(ctrlKey('V'))
	})
	waitUI(t, ui, "Explorer cut pasted", func() bool {
		return exists(filepath.Join(dst, "d", "y.txt")) && !exists(filepath.Join(src, "d")) && len(fm.queue.jobs) == 0
	})
	ui(func() {
		if clip.paths != nil {
			t.Error("clipboard not emptied after the cut")
		}
	})
}

// Something else copied after gofm's copy: nothing to paste, as in Explorer. When
// Windows' clipboard cannot be used, gofm's own copy is pasted.
func TestClipboardFallbacks(t *testing.T) {
	clip := &memClipboard{}
	withClip(t, clip)
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "a.txt"), "A", time.Now())
	fm := newTestFM(t)
	fm.left.chdir(src, "")
	fm.setActive(fm.left, true)
	fm.left.jumpTo("a.txt")
	fm.keys(ctrlKey('C'))
	clip.copyText()
	if items, _, _, _ := fm.clipboardSource(); items != nil || fm.clip != nil {
		t.Fatalf("after another copy: %q %+v", items, fm.clip)
	}
	// Windows' clipboard refuses the files: gofm's own copy, without "Explorer"
	clip.setErr = errors.New("busy")
	fm.keys(ctrlKey('C'))
	if fm.clip == nil || fm.clip.inSys || strings.Contains(fm.notice, "Explorer") {
		t.Fatalf("set error: %+v %q", fm.clip, fm.notice)
	}
	if items, cut, fromSys, _ := fm.clipboardSource(); len(items) != 1 || cut || fromSys {
		t.Fatalf("set error source: %q %v %v", items, cut, fromSys)
	}
	// it cannot be read: gofm's own copy too
	clip.setErr, clip.getErr = nil, errors.New("busy")
	fm.keys(ctrlKey('X'))
	if items, cut, fromSys, _ := fm.clipboardSource(); len(items) != 1 || !cut || fromSys {
		t.Fatalf("read error source: %q %v %v", items, cut, fromSys)
	}
	// no Windows clipboard at all (other systems)
	withClip(t, nil)
	fm.keys(ctrlKey('C'))
	if fm.clip == nil || fm.clip.inSys || strings.Contains(fm.notice, "Explorer") {
		t.Fatalf("no system clipboard: %+v %q", fm.clip, fm.notice)
	}
	if items, _, fromSys, _ := fm.clipboardSource(); len(items) != 1 || fromSys {
		t.Fatalf("no system clipboard source: %q", items)
	}
}

// A paste from the terminal (Ctrl+V in Windows Terminal) on the panels pastes the
// files, whatever the text; in a dialog the text goes to the field.
func TestTerminalPaste(t *testing.T) {
	clip := &memClipboard{}
	withClip(t, clip)
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(src, "p.txt"), "P", time.Now())
	fm := newTestFM(t)
	ui := runUI(t, fm)
	root := &pasteRoot{Pages: fm.pages, fm: fm}
	ui(func() {
		fm.left.chdir(dst, "")
		fm.setActive(fm.left, true)
		_ = clip.setFiles([]string{filepath.Join(src, "p.txt")}, false)
		root.PasteHandler()("C:\\whatever", func(tview.Primitive) {})
	})
	waitUI(t, ui, "pasted by the terminal", func() bool {
		return exists(filepath.Join(dst, "p.txt")) && len(fm.queue.jobs) == 0
	})
	ui(func() {
		fm.gotoDialog()
		root.PasteHandler()("typed", func(p tview.Primitive) { fm.app.SetFocus(p) })
		in, ok := fm.app.GetFocus().(*tview.InputField)
		if !ok || !strings.HasSuffix(in.GetText(), "typed") {
			t.Errorf("paste in a dialog: %T", fm.app.GetFocus())
		}
		closeAll(fm)
	})
}

// Ctrl+C in a dialog no longer stops the program (tview's default).
func TestCtrlCInDialog(t *testing.T) {
	fm := newTestFM(t)
	ui := runUI(t, fm)
	ui(func() { fm.gotoDialog() })
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModCtrl), // Windows Terminal
	} {
		fm.app.QueueEvent(ev)
		time.Sleep(50 * time.Millisecond)
		ui(func() {
			if len(fm.modals) != 1 {
				t.Errorf("dialog closed by %v", ev.Name())
			}
		})
	}
	ui(func() { closeAll(fm) })
	// on the panels Ctrl+C copies (also when the capture sees it): the program goes on
	fm.app.QueueEvent(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl))
	time.Sleep(50 * time.Millisecond)
	ui(func() {})
}

// In a field of a dialog Ctrl+C / Ctrl+X / Ctrl+V copy, cut and paste the selected
// text with Windows' clipboard (both encodings of the keys).
func TestFieldClipboard(t *testing.T) {
	if fieldTextArea(tview.NewInputField()) == nil {
		t.Fatal("tview's InputField has no textArea any more")
	}
	clip := &memClipboard{}
	withClip(t, clip)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	var in *tview.InputField
	send := func(ev *tcell.EventKey) {
		fm.app.QueueEvent(ev)
		time.Sleep(30 * time.Millisecond)
	}
	shiftLeft := func(n int) {
		for i := 0; i < n; i++ {
			send(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModShift))
		}
	}
	ui(func() {
		fm.gotoDialog()
		in = fm.app.GetFocus().(*tview.InputField)
		in.SetText("alpha beta")
	})
	shiftLeft(4)
	send(tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModCtrl)) // Windows Terminal
	ui(func() {
		if clip.txt != "beta" || in.GetText() != "alpha beta" || len(fm.modals) != 1 {
			t.Errorf("Ctrl+C: clipboard %q, field %q", clip.txt, in.GetText())
		}
	})
	send(tcell.NewEventKey(tcell.KeyEnd, 0, 0)) // after a copy the cursor stays at the start of the selection
	shiftLeft(4)
	send(tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)) // classic console
	ui(func() {
		if clip.txt != "beta" || in.GetText() != "alpha " {
			t.Errorf("Ctrl+X: clipboard %q, field %q", clip.txt, in.GetText())
		}
		clip.txt = "gamma\r\nsecond line" // copied in another program
	})
	send(tcell.NewEventKey(tcell.KeyRune, 'v', tcell.ModCtrl))
	ui(func() {
		if in.GetText() != "alpha gamma" {
			t.Errorf("Ctrl+V: field %q", in.GetText())
		}
	})
	// no Windows clipboard: gofm's own text
	withClip(t, nil)
	shiftLeft(5)
	send(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl))
	send(tcell.NewEventKey(tcell.KeyEnd, 0, 0))
	send(tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl))
	ui(func() {
		if fm.textClip != "gamma" || in.GetText() != "alpha gammagamma" {
			t.Errorf("own clipboard: %q, field %q", fm.textClip, in.GetText())
		}
		closeAll(fm)
	})
}

// The key bar and the key summary show Ctrl+C/X/V; Ctrl+O/I/P keep working.
func TestClipboardKeysShown(t *testing.T) {
	var bar []string
	for _, it := range keybarItems {
		bar = append(bar, it.key)
	}
	s := strings.Join(bar, " ")
	for _, k := range []string{"Ctrl+C", "Ctrl+X", "Ctrl+V"} {
		if !strings.Contains(s, k) {
			t.Errorf("key bar without %s", k)
		}
	}
	if strings.Contains(s, "Ctrl+O") || strings.Contains(s, "Ctrl+P") {
		t.Error("key bar still shows Ctrl+O/P")
	}
	clip := &memClipboard{}
	withClip(t, clip)
	d := t.TempDir()
	writeFile(t, filepath.Join(d, "a.txt"), "A", time.Now())
	fm := newTestFM(t)
	fm.left.chdir(d, "")
	fm.setActive(fm.left, true)
	fm.left.jumpTo("a.txt")
	for _, c := range []struct {
		l   byte
		cut bool
	}{{'O', false}, {'I', true}, {'C', false}, {'X', true}} {
		clip.paths = nil
		fm.keys(ctrlKey(c.l))
		if len(clip.paths) != 1 || clip.cut != c.cut {
			t.Errorf("Ctrl+%c: %+v", c.l, clip)
		}
	}
}

// The real Windows clipboard: only on request (it replaces the user's clipboard).
func TestWindowsClipboardReal(t *testing.T) {
	if os.Getenv("GOFM_TEST_CLIPBOARD") != "1" {
		t.Skip("set GOFM_TEST_CLIPBOARD=1 to use the real clipboard")
	}
	c := newSysClipboard()
	if c == nil {
		t.Skip("no system clipboard")
	}
	in := []string{filepath.Join(t.TempDir(), "città ✓.txt"), `C:\Windows`}
	for _, cut := range []bool{false, true} {
		if err := c.setFiles(in, cut); err != nil {
			t.Fatal(err)
		}
		got, gotCut, err := c.files()
		if err != nil || strings.Join(got, "|") != strings.Join(in, "|") || gotCut != cut {
			t.Fatalf("cut=%v: %q %v %v", cut, got, gotCut, err)
		}
	}
	s := c.seq()
	c.clear(s + 1) // another sequence number: untouched
	if got, _, _ := c.files(); len(got) != 2 {
		t.Fatal("cleared with another sequence number")
	}
	c.clear(c.seq())
	if got, _, _ := c.files(); got != nil {
		t.Fatalf("not cleared: %q", got)
	}
	// text (fields of the dialogs)
	if err := c.setText("città ✓ text"); err != nil {
		t.Fatal(err)
	}
	if s, err := c.text(); err != nil || s != "città ✓ text" {
		t.Fatalf("text: %q %v", s, err)
	}
	if got, _, _ := c.files(); got != nil {
		t.Fatalf("files after text: %q", got)
	}
}
