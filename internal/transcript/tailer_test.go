package transcript

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPartialAppendAndDuplicateRead(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(p, []byte("one\npar"), 0600)
	r := NewTailer(p)
	b, err := r.Read()
	if err != nil || len(b.Lines) != 1 || string(b.Lines[0]) != "one" || !b.Reset {
		t.Fatalf("first: %+v %v", b, err)
	}
	b, err = r.Read()
	if err != nil || len(b.Lines) != 0 || b.Reset {
		t.Fatalf("duplicate: %+v %v", b, err)
	}
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0600)
	f.WriteString("tial\ntwo\n")
	f.Close()
	b, err = r.Read()
	if err != nil || len(b.Lines) != 2 || string(b.Lines[0]) != "partial" || b.Reset {
		t.Fatalf("append: %+v %v", b, err)
	}
}
func TestTruncateReplacementAndSameSizeRewrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(p, []byte("long-line\n"), 0600)
	r := NewTailer(p)
	r.Read()
	os.WriteFile(p, []byte("new\n"), 0600)
	b, e := r.Read()
	if e != nil || !b.Reset || string(b.Lines[0]) != "new" {
		t.Fatalf("truncate %+v %v", b, e)
	}
	q := p + ".new"
	os.WriteFile(q, []byte("two\n"), 0600)
	os.Rename(q, p)
	b, e = r.Read()
	if e != nil || !b.Reset || string(b.Lines[0]) != "two" {
		t.Fatalf("replacement %+v %v", b, e)
	}
	os.WriteFile(p, []byte("one\n"), 0600)
	b, e = r.Read()
	if e != nil || !b.Reset || string(b.Lines[0]) != "one" {
		t.Fatalf("rewrite %+v %v", b, e)
	}
}
func TestMissingFileAndRecreation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	r := NewTailer(p)
	if _, e := r.Read(); e == nil {
		t.Fatal("missing hidden")
	}
	os.WriteFile(p, []byte("x\n"), 0600)
	b, e := r.Read()
	if e != nil || !b.Reset {
		t.Fatal(b, e)
	}
}

func TestModTimeChangeWithoutContentChangeDoesNotReset(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(p, []byte("replaced\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r := NewTailer(p)
	b, err := r.Read()
	if err != nil || !b.Reset || len(b.Lines) != 1 || string(b.Lines[0]) != "replaced" {
		t.Fatalf("initial: %+v %v", b, err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(p, future, future); err != nil {
		t.Fatal(err)
	}
	b, err = r.Read()
	if err != nil || b.Reset || len(b.Lines) != 0 {
		t.Fatalf("mtime-only change triggered reset: %+v %v", b, err)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("appended\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	b, err = r.Read()
	if err != nil || b.Reset || len(b.Lines) != 1 || string(b.Lines[0]) != "appended" {
		t.Fatalf("append after mtime change: %+v %v", b, err)
	}
}

func TestSameSizeRewritePastHeadAnchorResets(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	prefix := append(bytes.Repeat([]byte("a"), 5000), '\n')
	if err := os.WriteFile(p, append(bytes.Clone(prefix), []byte("old\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	r := NewTailer(p)
	if _, err := r.Read(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append(bytes.Clone(prefix), []byte("new\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(p, future, future); err != nil {
		t.Fatal(err)
	}
	b, err := r.Read()
	if err != nil || !b.Reset || len(b.Lines) != 2 || string(b.Lines[1]) != "new" {
		t.Fatalf("same-size rewrite past head anchor: %+v %v", b, err)
	}
}
