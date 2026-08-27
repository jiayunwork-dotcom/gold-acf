package archive

import (
	"os"
	"path/filepath"
	"testing"

	"gold-acf/internal/gold"
)

func TestRoundTripN7(t *testing.T) {
	c, err := gold.LoadConfig("../../example/n7.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := gold.BuildPair(c)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := gold.BuildReport(p)
	if err != nil {
		t.Fatal(err)
	}
	snap := Snapshot{
		Name:     c.Name,
		N:        p.N,
		Period:   p.Period(),
		ACFOK:    rep.ACFOK,
		CrossOK:  rep.CrossOK,
		Thrice:   rep.Thrice,
		ACFSetG:  rep.ACFSetG,
		CrossSet: rep.CrossSet,
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "n7.json")
	if err := WriteFile(path, snap); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Matches(snap) {
		t.Fatalf("mismatch %+v vs %+v", got, snap)
	}
	if !got.ACFOK || !got.CrossOK {
		t.Fatal("n=7 preferred pair must stay three-valued after reload")
	}
}

func TestEmptyRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestTruncatedRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("expected error")
	}
}
