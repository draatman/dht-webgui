package database

import (
	"path/filepath"
	"testing"
)

func TestMigrateLegacyPeerForeignKey(t *testing.T) {
	db, err := New(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`PRAGMA foreign_keys=OFF;
 CREATE TABLE torrents(info_hash TEXT PRIMARY KEY,name TEXT NOT NULL DEFAULT '',size INTEGER NOT NULL DEFAULT 0,piece_count INTEGER NOT NULL DEFAULT 0,created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP);
 CREATE TABLE peers(id INTEGER PRIMARY KEY AUTOINCREMENT,ip TEXT NOT NULL,port INTEGER NOT NULL,info_hash TEXT NOT NULL,country TEXT DEFAULT '',isp TEXT DEFAULT '',lat REAL DEFAULT 0,lon REAL DEFAULT 0,last_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,hit_count INTEGER NOT NULL DEFAULT 1,FOREIGN KEY(info_hash) REFERENCES torrents(info_hash) ON DELETE CASCADE);
 INSERT INTO peers(ip,port,info_hash) VALUES('198.51.100.4',6881,'');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertPeer(&Peer{IP: "203.0.113.1", Port: 6881, InfoHash: "", Source: "dht_node"}); err != nil {
		t.Fatalf("DHT-only peer rejected: %v", err)
	}
	peers, err := db.ListPeers(10, false)
	if err != nil || len(peers) != 2 {
		t.Fatalf("peers=%+v err=%v", peers, err)
	}
	rows, err := db.Query(`PRAGMA foreign_key_list(peers)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("legacy foreign key remains")
	}
}
