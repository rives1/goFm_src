package main

// Virtual table (v1.24): the panel's tview.Table no longer holds one cell per column
// for every entry. It reads its cells from panelContent, which builds them on demand
// from p.entries, only for the rows tview asks for: the rows on screen (and the
// cursor row). A render no longer costs work proportional to the listing — with
// 200 000 entries in a flat view each mark rebuilt a million cells — but only
// records the layout and forgets the cells built so far.

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// cellCacheMax bounds the cells kept between two renders: scrolling through a long
// listing builds new rows, and the cache is emptied when it grows past this.
const cellCacheMax = 2000

// panelContent is the tview.TableContent of a panel. Writes are ignored
// (TableContentReadOnly): the panel changes p.entries and calls render.
type panelContent struct {
	tview.TableContentReadOnly
	p *Panel

	// Layout of the rows, fixed by render.
	nameW      int  // cells for the name, 0 = no limit
	basic      bool // basic symbols instead of Nerd Font icons
	measureAll bool // folders show their totals (sorted by size)
	now        time.Time

	rows map[int]*[colCount]*tview.TableCell // rows built since the last render
}

const colCount = colDate + 1

func (c *panelContent) GetRowCount() int    { return len(c.p.entries) }
func (c *panelContent) GetColumnCount() int { return colCount }

// reset forgets the cells built so far; render calls it after any change.
func (c *panelContent) reset() {
	if c.rows == nil || len(c.rows) > cellCacheMax {
		c.rows = map[int]*[colCount]*tview.TableCell{}
		return
	}
	clear(c.rows)
}

func (c *panelContent) GetCell(row, column int) *tview.TableCell {
	if row < 0 || row >= len(c.p.entries) || column < 0 || column >= colCount {
		return nil
	}
	r := c.rows[row]
	if r == nil {
		if len(c.rows) >= cellCacheMax {
			clear(c.rows)
		}
		r = c.buildRow(row)
		c.rows[row] = r
	}
	if column == colIcon { // depends on which panel is active, not only on the entry
		c.styleIcon(r[colIcon], &c.p.entries[row])
	}
	return r[column]
}

// buildRow makes the cells of one row (what render did for every row up to v1.23).
func (c *panelContent) buildRow(i int) *[colCount]*tview.TableCell {
	p := c.p
	e := &p.entries[i]
	e.family() // computed once per entry, then kept (v1.17)
	marked := p.marked[e.name]
	color, attr := entryStyle(e, marked)
	mark := " "
	if marked {
		mark = "*"
	}
	name := e.name
	if e.isLink {
		name += " ~"
	}
	size := ""
	switch {
	case e.isUp:
		size = "UP"
	case e.isDrive:
		size = e.drive.label()
	case e.isShare:
		size = "SHARE"
	case e.isDir:
		size = "<DIR>"
		if marked || c.measureAll { // recursive total, "…" while measuring
			size = "…"
			if ds, ok := p.sizes[p.fullPath(e.name)]; ok && ds.done {
				size = humanSize(ds.size)
			}
		}
	default:
		size = humanSize(e.size)
	}
	date := ""
	if !e.mod.IsZero() {
		date = shortDate(e.mod, c.now)
	}
	if c.nameW > 0 {
		name = truncateName(name, c.nameW)
	}
	return &[colCount]*tview.TableCell{
		colMark: tview.NewTableCell(mark).SetTextColor(color).SetAttributes(attr),
		colIcon: tview.NewTableCell(string(iconFor(e, c.basic))).SetTextColor(iconColor(e)),
		colName: tview.NewTableCell(escapeName(name)).SetTextColor(color).SetAttributes(attr).SetExpansion(1),
		colSize: tview.NewTableCell(fmt.Sprintf("%*s", sizeColW, size)).SetTextColor(color),
		colDate: tview.NewTableCell(fmt.Sprintf("%-*s", dateColW, date)).SetTextColor(color),
	}
}

// styleIcon gives the icon its colours on the cursor row. The table paints the
// whole cursor row in one text colour, which suits the active panel (several family
// colours are unreadable on its cyan cursor); in the inactive panel the icon keeps
// its family colour on the dark cursor.
func (c *panelContent) styleIcon(cell *tview.TableCell, e *entry) {
	st := tcell.StyleDefault.Background(colCursorOffBg).Foreground(iconColor(e))
	if c.p.fm != nil && c.p.fm.active == c.p {
		st = tcell.StyleDefault.Background(colCursorBg).Foreground(colCursorFg)
	}
	cell.SetSelectedStyle(st)
}
