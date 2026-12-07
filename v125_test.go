package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// randomTree makes a tree of folders and files, with hidden ones and some files
// containing "needle"; it returns its root.
func randomTree(t *testing.T, seed int64, folders, files int) string {
	root := t.TempDir()
	r := rand.New(rand.NewSource(seed))
	dirs := []string{root}
	for i := 0; i < folders; i++ {
		parent := dirs[r.Intn(len(dirs))]
		name := fmt.Sprintf("d%03d", i)
		if r.Intn(10) == 0 {
			name = "." + name // hidden on every system
		}
		d := filepath.Join(parent, name)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, d)
	}
	for i := 0; i < files; i++ {
		d := dirs[r.Intn(len(dirs))]
		name := fmt.Sprintf("f%04d.txt", i)
		if r.Intn(12) == 0 {
			name = "." + name
		}
		body := strings.Repeat("x", r.Intn(300))
		if r.Intn(3) == 0 {
			body += "NeedLe"
		}
		writeFile(t, filepath.Join(d, name), body, time.Now())
	}
	return root
}

// v1.25: the content search reads several files at a time but returns what a search
// one file at a time returns, in the same order, also when the limit cuts it.
func TestSearchParallelSameResult(t *testing.T) {
	root := randomTree(t, 1, 40, 600)
	ref := func(namePat, content string, hidden bool, limit int) []string {
		var out []string
		needle := bytes.ToLower([]byte(content))
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if len(out) >= limit {
				return filepath.SkipAll
			}
			if err != nil || path == root {
				return nil
			}
			if !hidden && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if namePat != "" && !matchName(d.Name(), namePat) {
				return nil
			}
			if len(needle) > 0 && (!d.Type().IsRegular() || !fileContains(path, needle, &opCtx{})) {
				return nil
			}
			out = append(out, path)
			return nil
		})
		return out
	}
	for _, c := range []struct {
		name, text string
		hidden     bool
		limit      int
	}{
		{"", "needle", false, 2000}, {"", "needle", true, 2000}, {"*.txt", "needle", false, 7},
		{"f00", "", false, 2000}, {"", "NEEDLE", true, 1}, {"d0", "", true, 5},
	} {
		got := (&opCtx{}).search(root, c.name, c.text, c.hidden, c.limit)
		want := ref(c.name, c.text, c.hidden, c.limit)
		var paths []string
		for _, h := range got {
			paths = append(paths, h.path)
		}
		if strings.Join(paths, "\n") != strings.Join(want, "\n") {
			t.Errorf("%+v: %d results, want %d (or different order)", c, len(paths), len(want))
		}
		if len(want) == 0 {
			t.Errorf("%+v: the reference found nothing: bad test", c)
		}
	}
}

// v1.25: the flat view reads folders in parallel and gives the list of a walk in
// name order; the cap still holds.
func TestFlatScanParallelSameResult(t *testing.T) {
	root := randomTree(t, 2, 60, 800)
	ref := func(hidden bool) []string {
		var out []string
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || path == root {
				return nil
			}
			if !hidden && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.IsDir() {
				rel, _ := filepath.Rel(root, path)
				out = append(out, rel)
			}
			return nil
		})
		return out
	}
	for _, hidden := range []bool{false, true} {
		list, trunc := (&opCtx{}).flatScan(root, hidden)
		var got []string
		for _, e := range list {
			got = append(got, e.name)
		}
		if want := ref(hidden); strings.Join(got, "\n") != strings.Join(want, "\n") || trunc {
			t.Errorf("hidden %v: %d files, want %d (or different order), truncated %v", hidden, len(got), len(want), trunc)
		}
	}
	old := maxFlatEntries
	maxFlatEntries = 50
	defer func() { maxFlatEntries = old }()
	list, trunc := (&opCtx{}).flatScan(root, true)
	if len(list) != 50 || !trunc {
		t.Errorf("cap: %d files, truncated %v", len(list), trunc)
	}
}

// v1.25: the preparation of a copy reads folders in parallel; total and conflicts
// are those of a walk in source order.
func TestScanParallelSameResult(t *testing.T) {
	src := randomTree(t, 3, 50, 700)
	dst := t.TempDir()
	// copy about half of the files to the destination, to make conflicts
	r := rand.New(rand.NewSource(4))
	var wantConflicts []string
	var wantTotal int64
	_ = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, _ := d.Info()
		wantTotal += info.Size()
		if r.Intn(2) == 0 {
			rel, _ := filepath.Rel(src, path)
			writeFile(t, filepath.Join(dst, "tree", rel), "old", time.Now())
			wantConflicts = append(wantConflicts, rel)
		}
		return nil
	})
	pairs := []copyPair{{from: src, to: filepath.Join(dst, "tree")}}
	plan := (&opCtx{}).scan(pairs, false)
	var got []string
	for _, c := range plan.conflicts {
		rel, _ := filepath.Rel(src, c.src)
		got = append(got, rel)
	}
	if strings.Join(got, "\n") != strings.Join(wantConflicts, "\n") {
		t.Errorf("%d conflicts, want %d (or different order)", len(got), len(wantConflicts))
	}
	if plan.total != wantTotal || pairs[0].size != wantTotal {
		t.Errorf("total %d, size %d, want %d", plan.total, pairs[0].size, wantTotal)
	}
	// the tree kept for the copy engine is complete
	var count func(n *scanNode) int
	count = func(n *scanNode) int {
		k := 0
		if n.fi != nil && !n.fi.IsDir() {
			k = 1
		}
		for _, c := range n.children {
			k += count(c)
		}
		return k
	}
	if n := count(plan.roots[0]); n != 700 {
		t.Errorf("%d files in the scan tree, want 700", n)
	}
}

// v1.25: → on a branch never read reads it in the background: "…" at once, the tree
// answers, then the branch opens with the cursor where it was.
func TestTreeBackgroundRead(t *testing.T) {
	treeReadAsync = true
	defer func() { treeReadAsync = false }()
	root := treeFixture(t)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	var a *treeNode
	ui(func() {
		fm.left.chdir(root, "")
		fm.setActive(fm.left, true)
		fm.keys(ctrlKey('T'))
		tv := fm.tree
		// the cursor is on the folder of the panel, whose branch is not read yet
		a = tv.selected()
		if a == nil || a.loaded || filepath.Base(a.path) != filepath.Base(root) {
			t.Errorf("fixture: selected %+v", a)
			a = &treeNode{loaded: true}
			return
		}
		fm.keys(key(tcell.KeyRight, 0, 0))
		if !a.loading || a.loaded || tv.marker(a) != "…" {
			t.Errorf("not reading in the background: loading %v loaded %v marker %q", a.loading, a.loaded, tv.marker(a))
		}
		fm.keys(key(tcell.KeyRight, 0, 0)) // ignored while reading
	})
	waitUI(t, ui, "branch read", func() bool { return a.loaded && !a.loading })
	ui(func() {
		tv := fm.tree
		if !a.expanded || len(a.children) == 0 {
			t.Errorf("branch not opened: expanded %v, %d children", a.expanded, len(a.children))
		}
		if s := tv.selected(); s != a {
			t.Errorf("cursor moved to %v", s.name)
		}
		names := ""
		for _, c := range a.children {
			names += c.name + ","
		}
		if names != "a," {
			t.Errorf("children %q", names)
		}
		fm.toggleTree()
	})
}

// v1.25: lowerInto gives bytes.ToLower, also with non-ASCII text; the search still
// finds a text split across two chunks, with the buffers reused between files.
func TestLowerIntoAndChunks(t *testing.T) {
	dst := make([]byte, 64)
	for _, s := range []string{"", "ABC xyz 123", "MiXeD-Case_[]", "ÀÉÌ àéì", "ÉTÉ été", "\xff\xfeAB"} {
		if got, want := lowerInto(dst, []byte(s)), bytes.ToLower([]byte(s)); !bytes.Equal(got, want) {
			t.Errorf("%q: %q, want %q", s, got, want)
		}
	}
	d := t.TempDir()
	split := filepath.Join(d, "split.bin")
	body := bytes.Repeat([]byte("x"), containsChunk-3)
	body = append(body, []byte("NEEDLE")...) // "NEE" at the end of the first chunk
	if err := os.WriteFile(split, body, 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(d, "other.txt")
	writeFile(t, other, "nothing here", time.Now())
	var b containsBufs
	o := &opCtx{}
	if !fileContainsBuf(split, []byte("needle"), o, &b) {
		t.Error("text split across two chunks not found")
	}
	if fileContainsBuf(other, []byte("needle"), o, &b) || fileContainsBuf(split, []byte("eneedle"), o, &b) {
		t.Error("false match with reused buffers")
	}
	if !fileContainsBuf(split, []byte("xneedle"), o, &b) {
		t.Error("text before the chunk end not found")
	}
}
