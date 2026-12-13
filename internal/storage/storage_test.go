package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testHash = "0123456789abcdef0123456789abcdef01234567"

func TestSaveLoadAndSafePath(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "torrents"), 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(testHash, []byte("metadata")); err != nil {
		t.Fatal(err)
	}
	path, err := s.Path(strings.ToUpper(testHash))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != testHash+".torrent" {
		t.Fatalf("unexpected path %q", path)
	}
	if !s.Exists(testHash) {
		t.Fatal("saved torrent does not exist")
	}
	data, err := s.Load(testHash)
	if err != nil || string(data) != "metadata" {
		t.Fatalf("load=%q err=%v", data, err)
	}
	file, err := s.Open(testHash)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
}

func TestRejectsInvalidInfoHashes(t *testing.T) {
	s, err := New(t.TempDir(), 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, hash := range []string{"", "../escape", testHash + "zz", strings.Repeat("a", 64) + "x"} {
		if err := s.Save(hash, []byte("bad")); err == nil {
			t.Fatalf("accepted %q", hash)
		}
	}
	if _, err := os.Stat(filepath.Join(s.path, "escape.torrent")); !os.IsNotExist(err) {
		t.Fatal("path escaped storage")
	}
}
