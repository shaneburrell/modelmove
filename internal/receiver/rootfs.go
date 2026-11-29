package receiver

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/shaneburrell/modelmove/internal/manifest"
)

type rootFS struct {
	root *os.Root
}

func openRootFS(root string) (*rootFS, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("receiver: open destination root: %w", err)
	}
	return &rootFS{root: r}, nil
}

func (rfs *rootFS) close() error {
	if rfs.root == nil {
		return nil
	}
	err := rfs.root.Close()
	rfs.root = nil
	return err
}

func relName(rel string) string {
	return filepath.FromSlash(filepathToSlash(rel))
}

func filepathToSlash(rel string) string {
	return strings.ReplaceAll(rel, `\`, `/`)
}

func stageRelPath(manifestRel string) string {
	return path.Join(manifest.StateDir, "stage", filepath.ToSlash(filepath.FromSlash(manifestRel))+".part")
}

func splitParent(rel string) (dir, base string) {
	rel = path.Clean(filepathToSlash(rel))
	if rel == "." {
		return ".", ""
	}
	dir, base = path.Split(rel)
	if dir == "" {
		return ".", base
	}
	dir = strings.TrimSuffix(dir, "/")
	if dir == "" {
		dir = "."
	}
	return dir, base
}

func (rfs *rootFS) mkdirAll(rel string, perm os.FileMode) error {
	return rfs.root.MkdirAll(relName(rel), perm)
}

func (rfs *rootFS) openFile(rel string, flags int, perm os.FileMode) (*os.File, error) {
	return rfs.root.OpenFile(relName(rel), flags, perm)
}

func (rfs *rootFS) stat(rel string) (fs.FileInfo, error) {
	return rfs.root.Lstat(relName(rel))
}

func (rfs *rootFS) rename(fromRel, toRel string) error {
	return rfs.root.Rename(relName(fromRel), relName(toRel))
}

func (rfs *rootFS) remove(rel string) error {
	return rfs.root.Remove(relName(rel))
}

func (rfs *rootFS) chmod(rel string, mode os.FileMode) error {
	return rfs.root.Chmod(relName(rel), mode)
}

func (rfs *rootFS) chtimes(rel string, mtime time.Time) error {
	return rfs.root.Chtimes(relName(rel), mtime, mtime)
}

func (rfs *rootFS) syncDir(relDir string) {
	f, err := rfs.root.Open(relName(relDir))
	if err != nil {
		return
	}
	defer f.Close()
	_ = f.Sync()
}

func (rfs *rootFS) pruneEmptyDirs(relDir string) {
	dir := path.Clean(filepathToSlash(relDir))
	for dir != "." && dir != "" {
		entries, err := fs.ReadDir(rfs.root.FS(), dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if err := rfs.root.Remove(relName(dir)); err != nil {
			return
		}
		dir = path.Dir(dir)
	}
}
