package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// v1.24: the table builds cells only for the rows it draws, and a render forgets
// them, so marks, sizes and icons show at once.
func TestVirtualTable(t *testing.T) {
	p := newPanel(nil, "")
	p.entries = bigListing(50_000)
	p.width = 80
	p.render()
	s := tcell.NewSimulationScreen("UTF-8")
	_ = s.Init()
	s.SetSize(80, 30)
	p.table.SetRect(0, 0, 80, 30)
	p.table.Draw(s)
	if n := len(p.content.rows); n == 0 || n > 40 {
		t.Errorf("%d rows built for one screen of 30", n)
	}
	if p.table.GetRowCount() != 50_000 {
		t.Errorf("row count %d", p.table.GetRowCount())
	}
	// a mark is visible after render (the cells built before are forgotten)
	name := p.entries[3].name
	if strings.TrimSpace(p.table.GetCell(3, colMark).Text) != "" {
		t.Fatal("not marked yet")
	}
	p.marked[name] = true
	p.render()
	if p.table.GetCell(3, colMark).Text != "*" || cellFg(p.table.GetCell(3, colName)) != colMarked {
		t.Error("mark not shown after render")
	}
	// scrolling through the listing keeps the cache bounded
	for row := 0; row < 50_000; row += 7 {
		p.table.GetCell(row, colName)
	}
	if len(p.content.rows) > cellCacheMax {
		t.Errorf("cache grew to %d rows", len(p.content.rows))
	}
	// out of range
	if p.table.GetCell(50_000, 0).Text != "" || p.content.GetCell(-1, 0) != nil || p.content.GetCell(0, colCount) != nil {
		t.Error("cells out of range")
	}
	// the name is truncated to the width, as before
	p.entries[5].name = strings.Repeat("x", 200) + ".pdf"
	p.entries[5].lname, p.entries[5].fam = "", 0
	p.render()
	if txt := p.table.GetCell(5, colName).Text; !strings.HasSuffix(txt, "….pdf") || len([]rune(txt)) > 80 {
		t.Errorf("truncated name %q", txt)
	}
}
