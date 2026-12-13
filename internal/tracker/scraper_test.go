package tracker

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/draatman/bitmagnet-extended/internal/database"
)

func TestHTTPScrape(t *testing.T) {
	hash := "0123456789abcdef0123456789abcdef01234567"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/scrape" {
			t.Errorf("path=%s", r.URL.Path)
		}
		raw, err := hex.DecodeString(hash)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.URL.Query()["info_hash"]; len(got) != 1 || got[0] != string(raw) {
			t.Errorf("info_hash=%q", got)
		}
		_ = bencode.NewEncoder(w).Encode(scrapeResponse{Files: map[string]scrapeInfo{string(raw): {Complete: 7, Incomplete: 2, Downloaded: 20}}})
	}))
	defer server.Close()
	db, err := database.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	s := New(Config{DB: db, Timeout: time.Second})
	count, err := s.scrape(context.Background(), server.URL+"/announce", []string{hash})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count=%d", count)
	}
	scrapes, err := db.LatestTrackerScrapes(1)
	if err != nil || len(scrapes) != 1 || scrapes[0].Seeders != 7 || scrapes[0].Leechers != 2 {
		t.Fatalf("scrapes=%+v err=%v", scrapes, err)
	}
}

func TestScrapeURLValidation(t *testing.T) {
	if _, err := scrapeURL("udp://tracker:80/announce", nil); err == nil {
		t.Fatal("accepted UDP in HTTP scraper")
	}
	if _, err := scrapeURL("https://tracker.example/custom", nil); err == nil {
		t.Fatal("accepted non-announce path")
	}
}
