package main

// Clicks on the path in the top border of a panel (v1.27): a click on a folder of
// the path moves the panel there, with the cursor on the folder it came from; a
// click on the "…" of a path cut on the left opens Alt+L (Go to) with the whole
// path (user's choice). The current folder, the separators after it and the part
// in brackets ([sort: …]) do nothing.

import (
	"path/filepath"
	"strings"

	"github.com/rivo/uniseg"
)

// pathPart is a clickable part of the location shown in the title: runes
// [start, end) of the location string, and where a click there goes.
type pathPart struct {
	start, end int
	dir        string // disk folder ("" with inArch)
	inArch     bool   // a folder inside the archive shown (inner below)
	inner      string // slash-separated, "" = archive root
	sel        string // item to put the cursor on (the folder the panel comes from)
}

// diskParts splits a disk path into its folders: "C:\Users\me" → C:\, C:\Users,
// C:\Users\me; "\\server\share\x" → \\server (share list), \\server\share, …;
// "/home/me" → /, /home, /home/me. A separator belongs to the folder before it.
func diskParts(path string) []pathPart {
	sep := string(filepath.Separator)
	r := []rune(path)
	var parts []pathPart
	i := 0
	switch {
	case onWindows && strings.HasPrefix(path, `\\`): // UNC: \\server is the share list
		j := strings.Index(path[2:], sep)
		end := len(path)
		if j >= 0 {
			end = 2 + j
		}
		n := len([]rune(path[:end]))
		parts = append(parts, pathPart{start: 0, end: n, dir: path[:end]})
		i = n
	case filepath.VolumeName(path) != "": // C:
		v := filepath.VolumeName(path)
		n := len([]rune(v))
		if n < len(r) && string(r[n]) == sep {
			n++
		}
		parts = append(parts, pathPart{start: 0, end: n, dir: v + sep})
		i = n
	case strings.HasPrefix(path, sep): // "/" on Unix
		parts = append(parts, pathPart{start: 0, end: 1, dir: sep})
		i = 1
	}
	for i < len(r) {
		j := i
		for j < len(r) && string(r[j]) != sep {
			j++
		}
		end := j
		if j < len(r) {
			end = j + 1 // the separator after the name
		}
		if j > i {
			parts = append(parts, pathPart{start: i, end: end, dir: string(r[:j])})
		}
		i = end
	}
	// Each part puts the cursor on the next folder of the path.
	for k := 0; k+1 < len(parts); k++ {
		parts[k].sel = strings.TrimSuffix(string(r[parts[k+1].start:parts[k+1].end]), sep)
	}
	return parts
}

// titleParts are the clickable parts of the panel's location. The last part is
// where the panel is: clicking it does nothing (it is dropped here).
func (p *Panel) titleParts() []pathPart {
	switch {
	case p.dir == "" && p.arch == nil, p.inShareList():
		return nil // drive list, share list: no path to walk up
	case p.arch != nil:
		parts := diskParts(p.arch.path)
		n := len([]rune(p.arch.path))
		if len(parts) > 0 { // the archive file: its root
			last := &parts[len(parts)-1]
			last.dir, last.inArch, last.inner = "", true, ""
			last.end = n
		}
		if p.arch.inner != "" {
			parts[len(parts)-1].sel = strings.SplitN(p.arch.inner, "/", 2)[0]
			parts[len(parts)-1].end = n + 1 // the separator after the archive name
			segs := strings.Split(p.arch.inner, "/")
			pos := n + 1
			for k, s := range segs {
				l := len([]rune(s))
				part := pathPart{start: pos, end: pos + l, inArch: true, inner: strings.Join(segs[:k+1], "/")}
				if k+1 < len(segs) {
					part.end++ // separator
					part.sel = segs[k+1]
				}
				parts = append(parts, part)
				pos += l + 1
			}
		}
		return parts[:len(parts)-1]
	}
	parts := diskParts(p.dir)
	if len(parts) == 0 {
		return nil
	}
	return parts[:len(parts)-1]
}

// titleClick handles a left click at column x of the panel's top border. It reports
// whether the click was on the title.
func (p *Panel) titleClick(x int) bool {
	bx, _, _, _ := p.table.GetRect()
	col := x - (bx + 2) // the title is printed from bx+1 and starts with a space
	if col < 0 || p.titleShown == nil {
		return false
	}
	// Column → rune of the title as shown (wide characters take two columns).
	idx, w := -1, 0
	for i, r := range p.titleShown {
		rw := uniseg.StringWidth(string(r))
		if col >= w && col < w+rw {
			idx = i
			break
		}
		w += rw
	}
	if idx < 0 {
		return false
	}
	if p.titleCut > 0 {
		if idx == 0 { // the "…" of a path cut on the left: Go to (Alt+L) with the whole path
			p.fm.setActive(p, true)
			p.fm.gotoDialog()
			return true
		}
		idx += p.titleCut - 1
	}
	for _, part := range p.titleParts() {
		if idx >= part.start && idx < part.end {
			p.openPart(part)
			return true
		}
	}
	return true // the current folder or the brackets: nothing to do
}

// openPart moves the panel to a part of its path.
func (p *Panel) openPart(part pathPart) {
	p.fm.resetQuickSearch()
	if part.inArch && p.arch != nil {
		p.exitFlat()
		p.arch.inner = part.inner
		p.filter, p.marked = "", map[string]bool{}
		_ = p.load(part.sel)
		p.fm.updateStatus()
		return
	}
	p.chdir(part.dir, part.sel)
	p.fm.updateStatus()
}
