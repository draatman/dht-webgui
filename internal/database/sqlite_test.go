package database

import (
	"path/filepath"
	"testing"
	"time"
)

func TestPersistenceSearchAndPeerHits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.db")
	db, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatalf("idempotent migration: %v", err)
	}
	hash := "0123456789abcdef0123456789abcdef01234567"
	if err := db.InsertTorrent(&Torrent{InfoHash: hash}); err != nil {
		t.Fatal(err)
	}
	peer := &Peer{IP: "203.0.113.8", Port: 51413, InfoHash: hash, Country: "NL", Lat: 52, Lon: 4, Source: "get_peers"}
	if err := db.UpsertPeer(peer); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertPeer(&Peer{IP: peer.IP, Port: peer.Port, InfoHash: hash, Source: peer.Source}); err != nil {
		t.Fatal(err)
	}
	peers, err := db.ListPeers(10, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(peers) != 1 || peers[0].HitCount != 2 || peers[0].Country != "NL" {
		t.Fatalf("peer upsert failed: %+v", peers)
	}
	now := time.Now().UTC()
	full := &Torrent{InfoHash: hash, Name: "Example", Size: 42, PieceCount: 1, Files: []File{{Path: "folder/file.txt", Size: 42}}, MetadataAt: &now}
	if err := db.InsertTorrent(full); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetTorrent(hash)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Example" || !got.MetadataFetched || len(got.Files) != 1 || got.Files[0].Path != "folder/file.txt" {
		t.Fatalf("bad torrent: %+v", got)
	}
	results, total, err := db.SearchTorrents("exam", 10, 0)
	if err != nil || total != 1 || len(results) != 1 {
		t.Fatalf("search total=%d results=%v err=%v", total, results, err)
	}
	if err := db.RecordTrackerScrape("https://tracker/announce", hash, 3, 2, 9); err != nil {
		t.Fatal(err)
	}
	if err := db.RecordTrackerScrape("https://tracker/announce", hash, 4, 1, 10); err != nil {
		t.Fatal(err)
	}
	scrapes, err := db.LatestTrackerScrapes(10)
	if err != nil || len(scrapes) != 1 || scrapes[0].Seeders != 4 {
		t.Fatalf("scrapes=%+v err=%v", scrapes, err)
	}
}
