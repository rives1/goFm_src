package main

// Preparation of a copy or move (v1.17): ONE walk of the sources does what took three
// before (counting the bytes, finding the files that already exist, and the copy's
// own walk). Each source folder is read once; when the same folder exists at the
// destination it is read once too, and its names are compared in memory, instead of
// one stat per file on each side: on a network every stat is a round trip, so this
// is where a copy into an existing tree spent its time. The copy engine then uses the
// tree built here (folders not read here, e.g. after a failed rename, are read by the
// engine itself).

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// dirReaders is how many folders are read at the same time when building a flat view
// or preparing a copy (v1.25). On a share every folder listing is a round trip and
// several can be on the way at once; robocopy uses 8 threads by default.
const dirReaders = 8

// fanout runs work in at most n goroutines at a time; when all are busy the work
// runs at once in the caller's goroutine, so a deep tree never waits for a free slot
// (no deadlock) and the number of goroutines stays bounded.
type fanout struct{ slots chan struct{} }

func newFanout(n int) *fanout { return &fanout{slots: make(chan struct{}, n-1)} }

func (f *fanout) run(wg *sync.WaitGroup, work func()) {
	select {
	case f.slots <- struct{}{}:
		wg.Add(1)
		go func() {
			defer func() { <-f.slots; wg.Done() }()
			work()
		}()
	default:
		work()
	}
}

// scanNode is an item of the copy: its source information and, for a folder read by
// the scan, its children. dstInfo is what exists at the destination (nil = nothing).
type scanNode struct {
	src, dst string
	fi       fs.FileInfo // Lstat-like information of the source; nil = not known
	dstInfo  fs.FileInfo
	children []*scanNode
	scanned  bool // children read
}

// copyPlan is the result of the scan: one root per pair (same order), the files
// that already exist, the total of the regular files.
type copyPlan struct {
	roots     []*scanNode
	conflicts []fileConflict
	total     int64
}

// nameKey compares names the way the file system does (case-insensitive on Windows).
func nameKey(name string) string {
	if onWindows {
		return strings.ToLower(name)
	}
	return name
}

// scan prepares pairs: sizes (pairs[i].size), total, conflicts in source order. For a
// move, an item whose destination does not exist and that is on the same volume will
// simply be renamed: it is not read at all. Since v1.25 the folders are read by up to
// dirReaders goroutines; totals and conflicts are then collected in source order, so
// the result does not depend on which read finished first.
func (o *opCtx) scan(pairs []copyPair, move bool) *copyPlan {
	plan := &copyPlan{roots: make([]*scanNode, len(pairs))}
	f := newFanout(dirReaders)
	for i := range pairs {
		if o.cancelled() {
			break
		}
		n := &scanNode{src: pairs[i].from, dst: pairs[i].to}
		plan.roots[i] = n
		fi, err := os.Lstat(n.src)
		if err != nil {
			continue // the engine reports it
		}
		n.fi = fi
		if di, err := os.Lstat(n.dst); err == nil {
			n.dstInfo = di
		}
		if move && n.dstInfo == nil && sameVolume(n.src, filepath.Dir(n.dst)) {
			continue // an instant rename: nothing to read
		}
		before := plan.total
		o.scanNode(n, f)
		collectPlan(n, plan)
		pairs[i].size = plan.total - before
	}
	return plan
}

// scanNode reads a folder (source and, if it exists, destination) and its subfolders;
// the subfolders go to other goroutines while slots are free. It returns when the
// whole subtree has been read.
func (o *opCtx) scanNode(n *scanNode, f *fanout) {
	o.waitIfPaused()
	if o.cancelled() || n.fi == nil || !n.fi.IsDir() {
		return
	}
	des, err := os.ReadDir(n.src)
	if err != nil {
		return // not scanned: the engine reads it again and reports the error
	}
	var existing map[string]fs.DirEntry
	if n.dstInfo != nil && n.dstInfo.IsDir() {
		if dd, err := os.ReadDir(n.dst); err == nil {
			existing = make(map[string]fs.DirEntry, len(dd))
			for _, d := range dd {
				existing[nameKey(d.Name())] = d
			}
		}
	}
	n.children = make([]*scanNode, len(des))
	var sub sync.WaitGroup
	for i, de := range des {
		c := &scanNode{src: filepath.Join(n.src, de.Name()), dst: filepath.Join(n.dst, de.Name())}
		if info, err := de.Info(); err == nil {
			c.fi = info
		}
		if d, ok := existing[nameKey(de.Name())]; ok {
			if info, err := d.Info(); err == nil {
				c.dstInfo = info
			}
		}
		n.children[i] = c
		if c.fi != nil && c.fi.IsDir() {
			f.run(&sub, func() { o.scanNode(c, f) })
		}
	}
	sub.Wait()
	n.scanned = true
}

// collectPlan adds, in source order, the regular files of n to the total and the
// files that already exist at the destination to the conflicts.
func collectPlan(n *scanNode, plan *copyPlan) {
	if n.fi == nil {
		return
	}
	if n.fi.IsDir() {
		for _, c := range n.children {
			collectPlan(c, plan)
		}
		return
	}
	if n.fi.Mode().IsRegular() {
		plan.total += n.fi.Size()
	}
	if n.dstInfo != nil && !n.dstInfo.IsDir() {
		plan.conflicts = append(plan.conflicts, fileConflict{n.src, n.dst, n.fi, n.dstInfo})
	}
}

// findConflicts lists, in order, the files that would overwrite an existing file:
// top-level files, and files inside folders that will be merged. Items of different
// types (file against folder) are left to the copy, which reports them.
func (o *opCtx) findConflicts(pairs []copyPair) []fileConflict {
	return o.scan(append([]copyPair(nil), pairs...), false).conflicts
}
