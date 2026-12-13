package api

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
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
