package main

import (
	"archive/zip"
	"fmt"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// randomArchEntries is an archive listing with nested folders, explicit folder
// entries, names written with "\" or a leading "/", and duplicates.
func randomArchEntries(seed int64, n int) []archEntry {
	r := rand.New(rand.NewSource(seed))
	var out []archEntry
	for i := 0; i < n; i++ {
		depth := r.Intn(4)
		parts := []string{}
		for d := 0; d < depth; d++ {
			parts = append(parts, fmt.Sprintf("dir%d", r.Intn(4)))
		}
		dir := strings.Join(parts, "/")
		switch r.Intn(10) {
		case 0:
			if dir != "" {
				out = append(out, archEntry{name: dir + "/", isDir: true})
			}
			continue
		case 1:
			dir = strings.ReplaceAll(dir, "/", `\`)
		case 2:
			dir = "/" + dir
		}
		name := fmt.Sprintf("f%d.txt", r.Intn(50))
		if dir != "" && dir != "/" {
			name = strings.TrimSuffix(dir, "/") + "/" + name
			if strings.Contains(dir, `\`) {
				name = strings.ReplaceAll(name, "/", `\`)
			}
		}
		out = append(out, archEntry{name: name, size: uint64(r.Intn(1000))})
	}
	return out
}

// v1.26: the folder totals made in one pass equal the scan of all the entries that
// each folder needed before.
func TestArchFolderTotals(t *testing.T) {
	all := randomArchEntries(1, 3000)
	a := &archView{entries: all}
	folders := map[string]bool{}
	for _, e := range all {
		n := cleanArchName(e.name)
		for i := strings.LastIndexByte(n, '/'); i > 0; i = strings.LastIndexByte(n[:i], '/') {
			folders[n[:i]] = true
		}
	}
	folders["missing"] = true
	if len(folders) < 20 {
		t.Fatalf("only %d folders: bad fixture", len(folders))
	}
	for f := range folders {
		var want archTotal
		for _, e := range all {
			if !e.isDir && strings.HasPrefix(cleanArchName(e.name), f+"/") {
				want.files++
				want.size += int64(e.size)
			}
		}
		if got := a.folderTotal(f); got != want {
			t.Errorf("%q: %+v, want %+v", f, got, want)
		}
	}
}

// v1.26: find with the index equals findArchEntry (first of duplicates, missing names).
func TestArchFind(t *testing.T) {
	all := randomArchEntries(2, 2000)
	for i := range all {
		all[i].mode = os.FileMode(i) // tells duplicates apart
	}
	a := &archView{entries: all}
	names := []string{"nothing", ""}
	for _, e := range all {
		names = append(names, cleanArchName(e.name))
	}
	for _, n := range names {
		got, ok1 := a.find(n)
		want, ok2 := findArchEntry(all, n)
		if ok1 != ok2 || got.mode != want.mode || got.name != want.name {
			t.Errorf("%q: %v %v, want %v %v", n, got.name, ok1, want.name, ok2)
		}
	}
}

// v1.26: the selection filter of extractSelected with a set equals the old loop over
// the marked items (sibling items, names that share a prefix).
func TestSelectionPicker(t *testing.T) {
	old := func(items []string) func(string) (string, bool) {
		return func(name string) (string, bool) {
			for _, it := range items {
				if name == it {
					return path.Base(it), true
				}
				if strings.HasPrefix(name, it+"/") {
					return path.Base(it) + "/" + name[len(it)+1:], true
				}
			}
			return "", false
		}
	}
	for _, items := range [][]string{
		{"top1", "top10", "a.txt"},
		{"in/sub/x", "in/sub/x2", "in/sub/f.txt"},
		{"one"},
	} {
		newPick, oldPick := selectionPicker(items), old(items)
		for _, name := range []string{"top1", "top1/a", "top10/b/c", "top100/x", "top", "a.txt", "a.txt/x",
			"in/sub/x", "in/sub/x/y/z", "in/sub/x2/q", "in/sub/x3", "in/sub", "in/sub/f.txt", "one", "one/two", "onex", ""} {
			r1, ok1 := newPick(name)
			r2, ok2 := oldPick(name)
			if r1 != r2 || ok1 != ok2 {
				t.Errorf("%v %q: %q %v, want %q %v", items, name, r1, ok1, r2, ok2)
			}
		}
	}
}

// v1.26: one read of the archive for Alt+U gives the same answers as before, and
// extracting marked folders still writes every file (folders made once).
func TestArchiveRootsAndExtract(t *testing.T) {
	d := t.TempDir()
	mkZip := func(name string, entries ...string) string {
		p := filepath.Join(d, name)
		f, _ := os.Create(p)
		w := zip.NewWriter(f)
		for _, e := range entries {
			fw, _ := w.Create(e)
			if !strings.HasSuffix(e, "/") {
				_, _ = fw.Write([]byte(e))
			}
		}
		w.Close()
		f.Close()
		return p
	}
	single := mkZip("single.zip", "proj/", "proj/a.txt", "proj/sub/b.txt")
	multi := mkZip("multi.zip", "top/x.txt", "Other/sub/y.txt", "root.txt", "OTHER/z.txt", "deep/1/2/3/f.txt")
	if s, top := archiveRoots(single); !s || strings.Join(top, ",") != "proj" {
		t.Errorf("single: %v %v", s, top)
	}
	if s, top := archiveRoots(multi); s || strings.Join(top, ",") != "top,Other,deep" {
		t.Errorf("multi: %v %v", s, top)
	}
	if archiveSingleRoot(multi) || !archiveSingleRoot(single) || strings.Join(archiveTopFolders(multi), ",") != "top,Other,deep" {
		t.Error("archiveSingleRoot / archiveTopFolders")
	}
	dest := t.TempDir()
	o := &opCtx{}
	o.extractSelected(multi, []string{"deep", "Other", "root.txt"}, dest, false)
	if len(o.errs) != 0 {
		t.Fatalf("errors: %v", o.errs)
	}
	for _, f := range []string{"deep/1/2/3/f.txt", "Other/sub/y.txt", "root.txt"} {
		if got := readFile(t, filepath.Join(dest, filepath.FromSlash(f))); got != f {
			t.Errorf("%s: %q", f, got)
		}
	}
	if exists(filepath.Join(dest, "top")) {
		t.Error("an unmarked folder was extracted")
	}
}
