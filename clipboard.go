package main

// Clipboard (v1.16, Windows' clipboard since v1.29): Ctrl+C (or Ctrl+O) copies and
// Ctrl+X (or Ctrl+I) cuts the marked items (or the one under the cursor); Ctrl+V (or
// Ctrl+P) pastes them into the folder of the active panel, with every check and
// question of F5/F6 (items onto themselves, folders with the same name, existing
// files). After pasting cut items the clipboard is emptied; copied items can be pasted
// again.
//
// v1.29: on Windows the items also go to Windows' clipboard as Explorer puts them there
// (CF_HDROP and "Preferred DropEffect" for copy or cut, no text), so they
// can be pasted in Explorer, and files copied or cut in Explorer are pasted by gofm.
// Windows Terminal and the console keep Ctrl+V for pasting (with files on the
// clipboard they paste a path): gofm turns on bracketed paste and takes a paste
// arriving on the panels as Ctrl+V, whatever its text (the files are read from
// Windows' clipboard, not from the text). gofm's own copy (fm.clip) stays as a
// fallback when Windows' clipboard cannot be used, and outside Windows.
//
// Also here: the right mouse button marks or unmarks the item (v1.16).

import (
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// clipboard holds full paths of copied or cut items.
type clipboard struct {
	items []string
	cut   bool
	inSys bool   // v1.29: also put on Windows' clipboard
	seq   uint32 // Windows' clipboard sequence number right after that
}

// osClipboard is the system clipboard for files (v1.29): Windows' one, or nil.
type osClipboard interface {
	// setFiles replaces the clipboard with the files, as Explorer's copy or cut.
	setFiles(paths []string, cut bool) error
	// files returns the files on the clipboard (none: nil, no error) and whether
	// they were cut; an error means the clipboard could not be read.
	files() (paths []string, cut bool, err error)
	// seq changes every time the clipboard's content changes.
	seq() uint32
	// clear empties the clipboard if its content is still the one of sequence number s.
	clear(s uint32)
	// setText replaces the clipboard with text (v1.29: Ctrl+C/X in the fields of the
	// dialogs); text returns the text on the clipboard ("" if there is none).
	setText(s string) error
	text() (string, error)
}

// sysClip is Windows' clipboard (nil on other systems; the tests put a fake one).
var sysClip osClipboard = newSysClipboard()

// clipboardPut is Ctrl+C / Ctrl+O (cut=false) and Ctrl+X / Ctrl+I (cut=true).
func (fm *FM) clipboardPut(cut bool) {
	if fm.readOnlyHere() {
		return
	}
	items := fm.active.targets()
	if len(items) == 0 {
		return
	}
	fm.clip = &clipboard{items: items, cut: cut}
	where := ""
	if sysClip != nil {
		if err := sysClip.setFiles(items, cut); err == nil {
			fm.clip.inSys, fm.clip.seq = true, sysClip.seq()
			where = " (or in Explorer)"
		}
	}
	if cut {
		fm.notice = fmt.Sprintf("%s cut — Ctrl+V moves them to the folder of the active panel%s", describe(items), where)
	} else {
		fm.notice = fmt.Sprintf("%s copied — Ctrl+V pastes them into the folder of the active panel%s", describe(items), where)
	}
	fm.updateStatus()
}

// clipboardSource returns what Ctrl+V pastes: the files on Windows' clipboard (also
// copied or cut in Explorer) or, when it cannot be used, gofm's own copy. fromSys
// tells which one; s is the sequence number of Windows' clipboard when it was read.
func (fm *FM) clipboardSource() (items []string, cut, fromSys bool, s uint32) {
	if sysClip != nil {
		s = sysClip.seq()
		if paths, c, err := sysClip.files(); err == nil && len(paths) > 0 {
			return paths, c, true, s
		}
	}
	if fm.clip == nil || len(fm.clip.items) == 0 {
		return nil, false, false, s
	}
	if fm.clip.inSys && sysClip.seq() != fm.clip.seq {
		fm.clip = nil // something else was copied after it, as in Explorer
		return nil, false, false, s
	}
	return fm.clip.items, fm.clip.cut, false, s
}

// paste is Ctrl+V / Ctrl+P, and a paste of text from the terminal (v1.29).
func (fm *FM) paste() {
	src, cut, fromSys, s := fm.clipboardSource()
	if len(src) == 0 {
		fm.notice = "Nothing to paste: copy with Ctrl+C or cut with Ctrl+X first"
		fm.updateStatus()
		return
	}
	if fm.readOnlyHere() {
		return
	}
	p := fm.active
	var items []string
	for _, it := range src { // items deleted or moved meanwhile are dropped
		if _, err := os.Lstat(it); err == nil {
			items = append(items, it)
		}
	}
	// cut items are pasted once (v1.19: at once, since the paste may wait in the
	// queue); so are items that no longer exist
	if cut || len(items) == 0 {
		fm.clip = nil
		if cut && fromSys {
			sysClip.clear(s) // as Explorer does after pasting cut files
		}
	}
	if len(items) == 0 {
		fm.showMessage("Paste", "The copied items no longer exist.")
		return
	}
	fm.transfer(items, p.dir, cut, func() { p.reload() })
}

// ---------- text in the fields of the dialogs (v1.29) ----------

// In the fields of the dialogs (Rename, Go to, …) the text is selected with
// Shift+arrows or the mouse; Ctrl+C copies the selection, Ctrl+X cuts it and Ctrl+V
// pastes, with Windows' clipboard. tview's field keeps its own clipboard, with Ctrl+Q
// for copying, and in Windows Terminal it does not recognise Ctrl+X/V (they arrive as
// the letter with Ctrl): fieldClipboardKey connects the field to Windows' clipboard and
// turns the key into the one tview expects.

// fieldTextArea returns the text area inside a tview input field (an unexported
// field of tview v0.42: nil if a new tview changes it; TestFieldClipboard checks it).
func fieldTextArea(f *tview.InputField) *tview.TextArea {
	v := reflect.ValueOf(f).Elem().FieldByName("textArea")
	if !v.IsValid() || v.Type() != reflect.TypeOf((*tview.TextArea)(nil)) {
		return nil
	}
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem().Interface().(*tview.TextArea)
}

// copyText puts text on Windows' clipboard (or gofm's own when it cannot be used).
func (fm *FM) copyText(s string) {
	fm.textClip = s
	if sysClip != nil {
		_ = sysClip.setText(s)
	}
}

// pasteText is the text Ctrl+V inserts in a field: one line, since the fields have one.
func (fm *FM) pasteText() string {
	s := fm.textClip
	if sysClip != nil {
		if t, err := sysClip.text(); err == nil {
			s = t
		}
	}
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return s
}

// fieldClipboardKey handles Ctrl+C/X/V (l) when a field has the focus: it returns the
// key event for tview's field, or nil when the focus is not on a field.
func (fm *FM) fieldClipboardKey(l byte) *tcell.EventKey {
	f, ok := fm.app.GetFocus().(*tview.InputField)
	if !ok {
		return nil
	}
	if ta := fieldTextArea(f); ta != nil {
		ta.SetClipboard(fm.copyText, fm.pasteText)
	}
	switch l {
	case 'C':
		return tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModCtrl) // tview's copy
	case 'X':
		return tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)
	}
	return tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl)
}

// pasteRoot is the root of the application (v1.29): gofm's pages, plus the paste of
// the terminal (bracketed paste). On the panels a paste is Ctrl+V, whatever its text
// (Windows Terminal and the classic console keep Ctrl+V for pasting and never send
// it); in a dialog the text goes to the field that has the focus.
type pasteRoot struct {
	*tview.Pages
	fm *FM
}

func (r *pasteRoot) PasteHandler() func(string, func(tview.Primitive)) {
	return func(text string, setFocus func(tview.Primitive)) {
		if name, _ := r.GetFrontPage(); name == "main" {
			r.fm.keys(tcell.NewEventKey(tcell.KeyCtrlV, 'v', tcell.ModCtrl))
			return
		}
		if h := r.Pages.PasteHandler(); h != nil {
			h(text, setFocus)
		}
	}
}

// ---------- Windows' clipboard format for files (v1.29) ----------

// dropFilesHeader is the size of DROPFILES: pFiles, pt.x, pt.y, fNC, fWide.
const dropFilesHeader = 20

// encodeDropFiles builds the CF_HDROP data: DROPFILES followed by the paths in
// UTF-16, each ended by a zero, and a final zero.
func encodeDropFiles(paths []string) []byte {
	var u []uint16
	for _, p := range paths {
		u = append(u, utf16.Encode([]rune(p))...)
		u = append(u, 0)
	}
	u = append(u, 0)
	b := make([]byte, dropFilesHeader+2*len(u))
	binary.LittleEndian.PutUint32(b[0:], dropFilesHeader)
	binary.LittleEndian.PutUint32(b[16:], 1) // fWide
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[dropFilesHeader+2*i:], c)
	}
	return b
}

// decodeDropFiles reads CF_HDROP data (wide or ANSI paths); nil when it is not valid.
func decodeDropFiles(b []byte) []string {
	if len(b) < dropFilesHeader {
		return nil
	}
	off := int(binary.LittleEndian.Uint32(b[0:]))
	wide := binary.LittleEndian.Uint32(b[16:]) != 0
	if off < dropFilesHeader || off > len(b) {
		return nil
	}
	var out []string
	if wide {
		var cur []uint16
		for i := off; i+1 < len(b); i += 2 {
			c := binary.LittleEndian.Uint16(b[i:])
			if c != 0 {
				cur = append(cur, c)
				continue
			}
			if len(cur) == 0 {
				break // the final zero
			}
			out = append(out, string(utf16.Decode(cur)))
			cur = cur[:0]
		}
		return out
	}
	for _, s := range strings.Split(string(b[off:]), "\x00") {
		if s == "" {
			break
		}
		out = append(out, s)
	}
	return out
}

// rightClickMark marks or unmarks the row under the pointer and puts the cursor on it.
func (v *panelView) rightClickMark(event *tcell.EventMouse) bool {
	x, y := event.Position()
	if !v.InRect(x, y) {
		return false
	}
	row, _ := v.CellAt(x, y)
	p := v.p
	if row < 0 || row >= len(p.entries) {
		return false
	}
	p.flipMark(row)
	p.render()
	p.table.Select(row, 0)
	if p.fm != nil {
		p.fm.updateStatus()
	}
	return true
}

// rightClick handles the right button for a panel's MouseHandler.
func (v *panelView) rightClick(action tview.MouseAction, event *tcell.EventMouse, setFocus func(tview.Primitive)) bool {
	if action != tview.MouseRightClick {
		return false
	}
	if v.rightClickMark(event) {
		setFocus(v)
		return true
	}
	return false
}

// doubleClick (v1.18): a double click on a row acts as Enter (opens the folder, or
// the file with its program, or previews an archive entry). The first click of the
// pair has already put the cursor on the row; a double click that lands on another
// row (two quick clicks on different rows) only moves the cursor there.
func (v *panelView) doubleClick(action tview.MouseAction, event *tcell.EventMouse, setFocus func(tview.Primitive)) bool {
	if action != tview.MouseLeftDoubleClick {
		return false
	}
	x, y := event.Position()
	if !v.InRect(x, y) {
		return false
	}
	row, _ := v.CellAt(x, y)
	p := v.p
	if row < 0 || row >= len(p.entries) {
		return true
	}
	setFocus(v)
	if p.fm != nil && p.fm.active != p {
		p.fm.setActive(p, false)
	}
	if cur, _ := v.GetSelection(); cur != row {
		v.Select(row, 0)
		return true
	}
	p.enter()
	return true
}
