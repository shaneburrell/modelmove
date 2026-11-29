package receiver

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCommitDoesNotFollowSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	src := sourceDir(t)
	dst := filepath.Join(t.TempDir(), "out")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}

	outside := t.TempDir()
	victim := filepath.Join(outside, "victim.txt")
	if err := os.WriteFile(victim, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dst, "config.json")
	if err := os.Symlink(victim, link); err != nil {
		t.Fatal(err)
	}

	want := read(t, src, "config.json")
	apply(t, src, dst, defaults(dst))

	gotVictim, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotVictim) != "untouched" {
		t.Fatalf("victim was modified through a symlink: %q", gotVictim)
	}
	got, err := os.ReadFile(link)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("destination file = %q, want %q", got, want)
	}
	fi, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("destination should be a regular file, not a symlink")
	}
}

func TestDeleteDoesNotRemoveViaSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	src := sourceDir(t)
	dst := filepath.Join(t.TempDir(), "out")
	apply(t, src, dst, defaults(dst))
	write(t, dst, "stale/leftover.safetensors", randomBytes(512, 19))

	outside := t.TempDir()
	victim := filepath.Join(outside, "precious.txt")
	if err := os.WriteFile(victim, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := buildManifest(t, src)
	opt := defaults(dst)
	opt.Delete = true
	r, err := New(opt)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := r.Plan(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Deletes) != 1 {
		t.Fatalf("Deletes = %v", plan.Deletes)
	}
	stale := filepath.Join(dst, "stale/leftover.safetensors")
	if err := os.Remove(stale); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, stale); err != nil {
		t.Fatal(err)
	}
	sum, err := r.Finish()
	if err != nil {
		t.Fatal(err)
	}
	if sum.FilesDeleted != 1 {
		t.Fatalf("FilesDeleted = %d", sum.FilesDeleted)
	}
	if _, err := os.Stat(victim); err != nil {
		t.Fatalf("victim outside root was removed: %v", err)
	}
}
