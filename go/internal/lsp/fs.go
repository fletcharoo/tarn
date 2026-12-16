package lsp

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type memFile struct {
	name   string
	data   []byte
	offset int
}

func (f *memFile) Stat() (fs.FileInfo, error) {
	return memFileInfo{name: f.name, size: int64(len(f.data))}, nil
}

func (f *memFile) Read(p []byte) (int, error) {
	if f.offset >= len(f.data) {
		return 0, io.EOF
	}
	n := copy(p, f.data[f.offset:])
	f.offset += n
	return n, nil
}

func (f *memFile) Close() error {
	return nil
}

type memFileInfo struct {
	name string
	size int64
}

func (i memFileInfo) Name() string       { return i.name }
func (i memFileInfo) Size() int64        { return i.size }
func (i memFileInfo) Mode() fs.FileMode  { return 0o644 }
func (i memFileInfo) ModTime() time.Time { return time.Time{} }
func (i memFileInfo) IsDir() bool        { return false }
func (i memFileInfo) Sys() any           { return nil }

type overlayFS struct {
	root  string
	files map[string]string
}

func (o overlayFS) Open(name string) (fs.File, error) {
	name = strings.TrimPrefix(name, "/")
	if data, ok := o.files[name]; ok {
		return &memFile{name: filepath.Base(name), data: []byte(data)}, nil
	}
	return os.DirFS(o.root).Open(name)
}

func (o overlayFS) ReadFile(name string) ([]byte, error) {
	name = strings.TrimPrefix(name, "/")
	if data, ok := o.files[name]; ok {
		return []byte(data), nil
	}
	return os.ReadFile(filepath.Join(o.root, filepath.FromSlash(name)))
}

func (o overlayFS) Stat(name string) (fs.FileInfo, error) {
	name = strings.TrimPrefix(name, "/")
	if data, ok := o.files[name]; ok {
		return memFileInfo{name: filepath.Base(name), size: int64(len(data))}, nil
	}
	return os.Stat(filepath.Join(o.root, filepath.FromSlash(name)))
}

func splitRoot(absPath string) (root, fsPath string) {
	root = filepath.VolumeName(absPath) + string(filepath.Separator)
	fsPath = filepath.ToSlash(strings.TrimPrefix(absPath, root))
	return root, fsPath
}

func joinRoot(root, fsPath string) string {
	return filepath.Join(root, filepath.FromSlash(fsPath))
}

func companionModulePath(path string) (string, bool) {
	const testSuffix = ".test.tarn"
	if !strings.HasSuffix(path, testSuffix) {
		return "", false
	}
	return strings.TrimSuffix(path, testSuffix) + ".tarn", true
}
