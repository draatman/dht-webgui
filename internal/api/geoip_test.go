package api

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/geoip"
	"github.com/maxmind/mmdbwriter"
)

type zipFile struct{ *bytes.Reader }

func (zipFile) Close() error { return nil }

func makeZip(t *testing.T, names ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range names {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte("database")); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestGeoipZipEntry(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		role string
		ok   bool
	}{
		{"country", makeZip(t, "folder/GeoLite2-Country.mmdb"), "country", true},
		{"wrong role", makeZip(t, "GeoLite2-City.mmdb"), "country", false},
		{"duplicate", makeZip(t, "GeoLite2-Country.mmdb", "other/GeoLite2-Country.mmdb"), "country", false},
		{"broken", []byte("not zip"), "city", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := geoipZipEntry(zipFile{bytes.NewReader(tt.data)}, int64(len(tt.data)), tt.role)
			if (err == nil) != tt.ok {
				t.Fatalf("unexpected error: %v", err)
			}
			if err == nil {
				defer r.Close()
				content, err := io.ReadAll(r)
				if err != nil || strings.TrimSpace(string(content)) != "database" {
					t.Fatalf("unexpected contents: %q, %v", content, err)
				}
			}

		})
	}
}

func TestZipUploadInstallsReadableDatabase(t *testing.T) {
	tree, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "GeoLite2-Country", RecordSize: 24})
	if err != nil {
		t.Fatal(err)
	}
	var db bytes.Buffer
	if _, err := tree.WriteTo(&db); err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	entry, err := zw.Create("nested/GeoLite2-Country.mmdb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(db.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	reader, err := geoipZipEntry(zipFile{bytes.NewReader(archive.Bytes())}, int64(archive.Len()), "country")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	dir := t.TempDir()
	loader, err := geoip.New(geoip.Config{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}
	path, err := loader.Upload("country", reader)
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "GeoLite2-Country.mmdb") || !loader.Status().CountryReady {
		t.Fatalf("unexpected installation: %s, %+v", path, loader.Status())
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("database permissions = %04o, want 0644", info.Mode().Perm())
	}
}
