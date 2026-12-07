package main

// Folder history (v1.23): every panel remembers the locations it has shown, in the
// order they were visited, like a web browser. Alt+← goes back, Alt+→ forward; a new
// move after going back drops the locations ahead. The history lasts for the
// session only (user's choice). A location that cannot be opened any more is
// reported, removed from the history, and the panel stays where it is (user's choice).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// histMax is how many locations a panel remembers; the oldest are dropped.
const histMax = 100

// histLoc is one location of the history: a disk folder ("" = drive list,
// \\server = share list), or a folder inside an archive. sel is the item the
// cursor was on when the panel left the location, to put it back there.
type histLoc struct {
	dir   string // disk folder (for an archive: the folder that contains it)
	arch  string // archive file, "" outside archives
	inner string // folder inside the archive, slash-separated, "" = root
	sel   string
}

// here is the panel's current location as a history entry.
func (p *Panel) here() histLoc {
	if p.arch != nil {
		return histLoc{dir: p.dir, arch: p.arch.path, inner: p.arch.inner}
	}
	return histLoc{dir: p.dir}
}

// same reports whether two entries are the same location (the cursor does not count).
func (a histLoc) same(b histLoc) bool {
	if a.arch != "" || b.arch != "" {
		return samePath(a.arch, b.arch) && a.inner == b.inner
	}
	return samePath(a.dir, b.dir)
}

// display is the location as the user knows it.
func (a histLoc) display() string {
	switch {
	case a.arch != "" && a.inner != "":
		return a.arch + string(filepath.Separator) + filepath.FromSlash(a.inner)
	case a.arch != "":
		return a.arch
	case a.dir == "":
		return "drive list"
	}
	return a.dir
}

// noteLocation records the location just loaded. prevSel is the item the cursor was
// on in the listing shown before, kept with the location being left. Moves made by
// the history itself (Alt+←/→) and re-reads of the same location record nothing.
func (p *Panel) noteLocation(prevSel string) {
	if p.histNav {
		return // goHistory keeps the cursor of the location left and sets the position
	}
	now := p.here()
	if len(p.hist) > 0 {
		cur := &p.hist[p.histPos]
		if cur.same(now) {
			return
		}
		if prevSel != "" {
			cur.sel = prevSel
		}
	}
	if len(p.hist) > 0 {
		p.hist = p.hist[:p.histPos+1] // a new move drops the locations ahead
	}
	p.hist = append(p.hist, now)
	if len(p.hist) > histMax {
		p.hist = append([]histLoc(nil), p.hist[len(p.hist)-histMax:]...)
	}
	p.histPos = len(p.hist) - 1
}

// goHistory moves the panel delta steps in its history (-1 back, +1 forward).
func (p *Panel) goHistory(delta int) {
	words := map[int]string{-1: "previous", 1: "next"}
	i := p.histPos + delta
	if len(p.hist) == 0 || i < 0 || i >= len(p.hist) {
		p.fm.notice = "History: no " + words[delta] + " folder"
		p.fm.updateStatus()
		return
	}
	if e := p.current(); e != nil && !e.isUp {
		p.hist[p.histPos].sel = e.name // the cursor comes back here later
	}
	target := p.hist[i]
	p.histNav = true
	err := p.openLoc(target)
	p.histNav = false
	if err != nil {
		p.hist = append(p.hist[:i:i], p.hist[i+1:]...)
		if i < p.histPos {
			p.histPos--
		}
		why := "It cannot be opened:"
		if errors.Is(err, os.ErrNotExist) {
			why = "It no longer exists:"
		}
		p.fm.showMessage("History", fmt.Sprintf("%s\n%s\n\n%v\n\nIt has been removed from the history.", why, target.display(), err))
		return
	}
	p.histPos = i
	p.fm.updateStatus()
}

// errNotInArchive is returned for an archive folder that is no longer in the archive.
var errNotInArchive = fmt.Errorf("folder not found in the archive: %w", os.ErrNotExist)

// openLoc shows a location of the history; on error the panel is unchanged.
func (p *Panel) openLoc(t histLoc) error {
	if t.arch == "" {
		return p.tryChdir(t.dir, t.sel)
	}
	if _, err := os.Stat(t.arch); err != nil {
		return err
	}
	entries, closer, err := openArchive(t.arch)
	if err != nil {
		return err
	}
	if t.inner != "" && !archHasFolder(entries, t.inner) {
		closer.Close()
		return errNotInArchive
	}
	// The folder that contains the archive first (it closes any archive shown), then
	// the archive itself.
	if err := p.tryChdir(filepath.Dir(t.arch), filepath.Base(t.arch)); err != nil {
		closer.Close()
		return err
	}
	p.arch = &archView{path: t.arch, entries: entries, closer: closer, inner: t.inner}
	p.filter, p.marked = "", map[string]bool{}
	return p.load(t.sel)
}

// archHasFolder reports whether folder inner (slash-separated) exists in the archive,
// as an entry of its own or as the prefix of one.
func archHasFolder(entries []archEntry, inner string) bool {
	for _, e := range entries {
		n := cleanArchName(e.name)
		if n == inner || strings.HasPrefix(n, inner+"/") {
			return true
		}
	}
	return false
}
