package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// queueTitles lists the jobs of the queue by the base name of their destination.
func queueTitles(fm *FM) string {
	var s []string
	for _, j := range fm.queue.jobs {
		s = append(s, filepath.Base(j.title[strings.LastIndex(j.title, "→ ")+len("→ "):]))
	}
	return strings.Join(s, ",")
}

// copyTo queues a copy of all the files of src to dst (from the left panel).
func copyTo(fm *FM, src, dst string) {
	fm.left.chdir(src, "")
	fm.right.chdir(dst, "")
	fm.setActive(fm.left, true)
	fm.keys(ctrlKey('A'))
	fm.keys(key(tcell.KeyF5, 0, 0))
}

// v1.28: Run now moves a waiting job to the front: the running copy is suspended at
// once, put right after it, and goes on from where it stopped when its turn comes.
func TestRunNowSuspendsAndResumes(t *testing.T) {
	src := t.TempDir()
	fill(t, src, 12)
	root := t.TempDir()
	d1, d2, d3 := filepath.Join(root, "one"), filepath.Join(root, "two"), filepath.Join(root, "three")
	for _, d := range []string{d1, d2, d3} {
		mkdirAll(t, d)
	}
	log := slowCopies(t, 60*time.Millisecond)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	ui(func() {
		copyTo(fm, src, d1)
		copyTo(fm, src, d2)
		copyTo(fm, src, d3)
	})
	waitUI(t, ui, "first copy under way", func() bool { j := fm.currentJob(); return j.o != nil && j.o.files.Load() >= 2 })
	var first *job
	ui(func() {
		first = fm.currentJob()
		fm.keys(key(tcell.KeyF8, 0, 0))
		fm.qpane.list.Select(1, 0) // the copy to "three"
		fm.keys(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModCtrl))
		if got := queueTitles(fm); got != "three,one,two" {
			t.Errorf("order after Run now: %s", got)
		}
		if !first.o.suspended.Load() {
			t.Error("the running copy is not suspended")
		}
		if !strings.Contains(fm.notice, "Running now") || !strings.Contains(fm.notice, "suspended") {
			t.Errorf("notice %q", fm.notice)
		}
		fm.refreshQueue()
		if txt := fm.qpane.list.GetCell(0, 0).Text; !strings.Contains(txt, "suspended at") {
			t.Errorf("list row of the suspended job: %q", txt)
		}
	})
	waitUI(t, ui, "all the copies", func() bool { return len(fm.queue.jobs) == 0 })
	for _, d := range []string{d1, d2, d3} {
		if n := len(mustRead(d)); n != 12 {
			t.Errorf("%s: %d files", filepath.Base(d), n)
		}
	}
	// No file of "one" started while "three" was running, and "two" came last.
	seq := strings.Join(*log, ",")
	firstThree, lastThree := strings.Index(seq, "three"), strings.LastIndex(seq, "three")
	if strings.Contains(seq[firstThree:lastThree], "one") {
		t.Errorf("the suspended copy went on: %s", seq)
	}
	if strings.Contains(seq[strings.Index(seq, "two"):], "one") || strings.Contains(seq[strings.Index(seq, "two"):], "three") {
		t.Errorf("order of the copies: %s", seq)
	}
	if !strings.Contains(seq[lastThree:], "one") {
		t.Errorf("the suspended copy did not resume after: %s", seq)
	}
}

// Up and Down (buttons and Shift+↑/↓) change the order of the waiting jobs; the
// ends say so; nothing goes before the running job but by Run now.
func TestQueueMoveUpDown(t *testing.T) {
	src := t.TempDir()
	fill(t, src, 2)
	root := t.TempDir()
	gate := make(chan struct{})
	orig := copyOneFile
	copyOneFile = func(o *opCtx, s, d string, fi fs.FileInfo) error { <-gate; return orig(o, s, d, fi) }
	t.Cleanup(func() { copyOneFile = orig })
	fm := newTestFM(t)
	ui := runUI(t, fm)
	ui(func() {
		for _, n := range []string{"a", "b", "c", "d"} {
			mkdirAll(t, filepath.Join(root, n))
			copyTo(fm, src, filepath.Join(root, n))
		}
	})
	waitUI(t, ui, "first job running", func() bool { j := fm.currentJob(); return j.o != nil })
	ui(func() {
		fm.keys(key(tcell.KeyF8, 0, 0))
		fm.qpane.list.Select(2, 0) // d
		fm.keys(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModShift))
		if got := queueTitles(fm); got != "a,b,d,c" {
			t.Errorf("Shift+↑: %s", got)
		}
		if row, _ := fm.qpane.list.GetSelection(); row != 1 {
			t.Errorf("the moved job is not chosen: row %d", row)
		}
		fm.queueMove(-1)
		if got := queueTitles(fm); got != "a,d,b,c" {
			t.Errorf("Up: %s", got)
		}
		fm.queueMove(-1)
		if got := queueTitles(fm); got != "a,d,b,c" || !strings.Contains(fm.notice, "Run now") {
			t.Errorf("Up at the top: %s, notice %q", got, fm.notice)
		}
		fm.qpane.list.Select(2, 0) // c
		fm.keys(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModShift))
		if !strings.Contains(fm.notice, "last") {
			t.Errorf("Down at the end: notice %q", fm.notice)
		}
		fm.qpane.list.Select(1, 0) // b
		fm.queueMove(1)
		if got := queueTitles(fm); got != "a,d,c,b" {
			t.Errorf("Down: %s", got)
		}
		// the buttons are there, after Remove
		var labels []string
		for i := 0; i < fm.qpane.form.GetButtonCount(); i++ {
			labels = append(labels, fm.qpane.form.GetButton(i).GetLabel())
		}
		if strings.Join(labels, ",") != "Pause,Cancel,Remove,Up,Down,Run now" {
			t.Errorf("buttons %v", labels)
		}
	})
	close(gate)
	waitUI(t, ui, "all done", func() bool { return len(fm.queue.jobs) == 0 })
}

// While the current job checks the folders or asks, Run now is refused.
func TestRunNowWhileAsking(t *testing.T) {
	fm := newTestFM(t)
	fm.enqueue("Copy x → asking", func(j *job) {}) // stays at its questions
	fm.enqueue("Copy y → next", func(j *job) {})
	fm.qpane.list.Select(0, 0)
	fm.queueRunNow()
	if queueTitles(fm) != "asking,next" || !strings.Contains(fm.notice, "wait until") {
		t.Errorf("order %s, notice %q", queueTitles(fm), fm.notice)
	}
}

// Remove on a suspended job cancels it; Quit with a suspended job cancels both.
func TestSuspendedRemoveAndQuit(t *testing.T) {
	src := t.TempDir()
	fill(t, src, 10)
	root := t.TempDir()
	d1, d2, d3 := filepath.Join(root, "one"), filepath.Join(root, "two"), filepath.Join(root, "three")
	for _, d := range []string{d1, d2, d3} {
		mkdirAll(t, d)
	}
	slowCopies(t, 80*time.Millisecond)
	fm := newTestFM(t)
	ui := runUI(t, fm)
	ui(func() {
		copyTo(fm, src, d1)
		copyTo(fm, src, d2)
	})
	waitUI(t, ui, "first copy under way", func() bool { j := fm.currentJob(); return j.o != nil && j.o.files.Load() >= 1 })
	var first *job
	ui(func() {
		first = fm.currentJob()
		fm.qpane.list.Select(0, 0)
		fm.queueRunNow() // two runs, one is suspended
		fm.qpane.list.Select(0, 0)
		fm.queueRemove() // remove the suspended one: cancelled
		if !first.o.cancelled() || !strings.Contains(fm.notice, "Cancelling") {
			t.Errorf("Remove of a suspended job: cancelled %v, notice %q", first.o.cancelled(), fm.notice)
		}
	})
	waitUI(t, ui, "suspended job gone", func() bool { return len(fm.queue.jobs) == 1 && fm.queue.jobs[0] != first })
	if len(mustRead(d1)) == 10 {
		t.Error("the removed copy finished anyway")
	}
	// suspend again, then quit: both are cancelled
	ui(func() { copyTo(fm, src, d3) })
	waitUI(t, ui, "second copy under way", func() bool { j := fm.currentJob(); return j.o != nil && j.o.files.Load() >= 1 })
	ui(func() {
		fm.qpane.list.Select(0, 0)
		fm.queueRunNow()
		fm.keys(ctrlKey('W'))
		fm.app.GetFocus().InputHandler()(tcell.NewEventKey(tcell.KeyTab, 0, 0), nil)
		pressEnter(fm) // Quit
	})
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) && !quitting(fm) {
		time.Sleep(20 * time.Millisecond)
	}
	if !quitting(fm) {
		t.Fatal("did not quit")
	}
	if len(mustRead(d2)) == 10 && len(mustRead(d3)) == 10 {
		t.Error("nothing was cancelled")
	}
}

func mkdirAll(t *testing.T, d string) {
	t.Helper()
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
}
