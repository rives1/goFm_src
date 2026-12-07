package main

// Movable divider between the two panels (v1.27). The divider is where the borders
// of the two panels meet: dragging it with the mouse moves it left or right; a
// double click puts it back in the middle. The width lasts for the session only
// (user's choice) and is kept as a proportion, so it follows a resized window. The
// handle is the left border of the right panel, and the right border of the left
// panel when that panel shows no scroll bar (there the border is the scroll bar,
// v1.15).

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// splitHalf is the proportion of the left side, in thousandths, at start.
const splitHalf = 500

// splitMinWidth is the narrowest a side can be dragged to, in columns: the borders,
// the mark and icon, a name of 6 cells, the size and the date (34), so that the
// columns of a panel stay readable.
const splitMinWidth = 2 + leadW + 6 + sizeColW + dateColW + 2

// splitFlex is the row with the two panels (or the tree and the right panel).
type splitFlex struct {
	*tview.Flex
	fm       *FM
	dragging bool
}

// fillPanels puts left and right in the row with the current proportion (also after
// Ctrl+U and when the tree opens or closes).
func (fm *FM) fillPanels(left, right tview.Primitive) {
	fm.panelsBox.Clear().
		AddItem(left, 0, fm.split, true).
		AddItem(right, 0, 1000-fm.split, false)
}

// setSplit sets the proportion of the left side (thousandths) and resizes the row.
func (fm *FM) setSplit(split int) {
	fm.split = split
	s := fm.panelsBox
	if s.GetItemCount() == 2 {
		s.ResizeItem(s.GetItem(0), 0, split)
		s.ResizeItem(s.GetItem(1), 0, 1000-split)
	}
}

// tableOf is the table of a panel or of the tree.
func tableOf(p tview.Primitive) *tview.Table {
	switch t := p.(type) {
	case *panelView:
		return t.Table
	case *scrollTable:
		return t.Table
	}
	return nil
}

// hasScrollbar reports whether the side shows a scroll bar on its right border.
func hasScrollbar(p tview.Primitive) bool {
	t := tableOf(p)
	if t == nil {
		return false
	}
	_, _, _, h := t.GetRect()
	off, _ := t.GetOffset()
	_, _, ok := scrollThumb(t.GetRowCount(), h-2, off)
	return ok
}

// onDivider reports whether (x, y) is on the handle of the divider.
func (s *splitFlex) onDivider(x, y int) bool {
	if s.GetItemCount() != 2 {
		return false
	}
	l, r := s.GetItem(0), s.GetItem(1)
	lx, ly, lw, lh := l.GetRect()
	rx, _, _, _ := r.GetRect()
	if y < ly || y >= ly+lh {
		return false
	}
	return x == rx || (x == lx+lw-1 && !hasScrollbar(l))
}

// dragTo moves the divider so that the right side starts at column x.
func (s *splitFlex) dragTo(x int) {
	bx, _, bw, _ := s.GetRect()
	if bw < 2*splitMinWidth {
		return
	}
	left := min(max(x-bx, splitMinWidth), bw-splitMinWidth)
	// tview gives the left side floor(bw × split / 1000) columns: round up.
	s.fm.setSplit((left*1000 + bw - 1) / bw)
}

func (s *splitFlex) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
	return func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
		x, y := event.Position()
		if s.dragging {
			switch action {
			case tview.MouseMove:
				s.dragTo(x)
			case tview.MouseLeftUp:
				s.dragging = false
				return true, nil
			}
			return true, s // keep the mouse until the button is released
		}
		if s.onDivider(x, y) {
			switch action {
			case tview.MouseLeftDown:
				s.dragging = true
				return true, s
			case tview.MouseLeftDoubleClick:
				s.fm.setSplit(splitHalf)
				return true, nil
			case tview.MouseLeftUp, tview.MouseLeftClick:
				return true, nil
			}
		}
		return s.Flex.MouseHandler()(action, event, setFocus)
	}
}
