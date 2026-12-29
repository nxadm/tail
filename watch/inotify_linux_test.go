package watch

import (
	"io/ioutil"
	"os"
	"testing"
	"time"

	"gopkg.in/tomb.v1"
)

func TestSameSizeWriteAfterEOF(t *testing.T) {
	f, err := ioutil.TempFile("", "tail-same-size")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.WriteString("one\n"); err != nil {
		t.Fatal(err)
	}
	// Make the change observable even on filesystems with coarse timestamps.
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(f.Name(), old, old); err != nil {
		t.Fatal(err)
	}
	var stop tomb.Tomb
	defer stop.Kill(nil)
	changes, err := NewInotifyFileWatcher(f.Name()).ChangeEvents(&stop, 4)
	if err != nil {
		t.Fatal(err)
	}
	// A truncate and rewrite can look like one write of the same size
	// by the time the watcher stats the file.
	if _, err := f.WriteAt([]byte("two\n"), 0); err != nil {
		t.Fatal(err)
	}
	select {
	case <-changes.Truncated:
	case <-changes.Modified:
		t.Fatal("same-size rewrite left the reader at EOF")
	case <-time.After(3 * time.Second):
		t.Fatal("no change notification")
	}
}
