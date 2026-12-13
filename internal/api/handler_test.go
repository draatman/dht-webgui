package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/storage"
	"github.com/gin-gonic/gin"
)

type countingResolver struct{ calls int }

func (r *countingResolver) Resolve(context.Context, string) (*database.Torrent, error) {
	r.calls++
	return nil, nil
}

func TestCachedSearchAndDownload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	db, err := database.New(filepath.Join(dir, "index.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	store, err := storage.New(filepath.Join(dir, "torrents"), 5)
	if err != nil {
		t.Fatal(err)
	}
	hash := "0123456789abcdef0123456789abcdef01234567"
	now := time.Now()
	if err := db.InsertTorrent(&database.Torrent{InfoHash: hash, Name: "Cached Example", MetadataAt: &now, Files: []database.File{{Path: "file.txt", Size: 5}}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(hash, []byte("torrent")); err != nil {
		t.Fatal(err)
	}
	resolver := &countingResolver{}
	server := New(Config{DB: db, Store: store, Resolver: resolver})
	request := httptest.NewRequest(http.MethodGet, "/torrents?q=cached", nil)
	response := httptest.NewRecorder()
	server.Router().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("search status=%d body=%s", response.Code, response.Body)
	}
	var body struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Total != 1 {
		t.Fatalf("body=%s err=%v", response.Body, err)
	}
	request = httptest.NewRequest(http.MethodGet, "/torrents/"+hash+"/download", nil)
	response = httptest.NewRecorder()
	server.Router().ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Body.String() != "torrent" {
		t.Fatalf("download status=%d body=%q", response.Code, response.Body)
	}
	if resolver.calls != 0 {
		t.Fatalf("cache-aside resolver called %d times", resolver.calls)
	}
}

func TestRejectsInvalidHash(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := database.New(filepath.Join(t.TempDir(), "index.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	store, err := storage.New(t.TempDir(), 5)
	if err != nil {
		t.Fatal(err)
	}
	server := New(Config{DB: db, Store: store, Resolver: &countingResolver{}})
	request := httptest.NewRequest(http.MethodGet, "/torrents/../escape", nil)
	response := httptest.NewRecorder()
	server.Router().ServeHTTP(response, request)
	if response.Code == http.StatusOK {
		t.Fatal("invalid path succeeded")
	}
}
