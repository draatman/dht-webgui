package database

import "fmt"

// migrateLegacyPeers removes the original infohash foreign key. DHT nodes and
// clients are observable peers too, and legitimately have no associated torrent.
func (db *DB) migrateLegacyPeers() error {
	rows, err := db.Query(`PRAGMA foreign_key_list(peers)`)
	if err != nil {
		return err
	}
	legacy := rows.Next()
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if !legacy {
		return nil
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	defer db.Exec(`PRAGMA foreign_keys=ON`)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`ALTER TABLE peers RENAME TO peers_legacy`); err != nil {
		return fmt.Errorf("rename legacy peers: %w", err)
	}
	if _, err := tx.Exec(`CREATE TABLE peers (
 id INTEGER PRIMARY KEY AUTOINCREMENT, ip TEXT NOT NULL, port INTEGER NOT NULL DEFAULT 0,
 info_hash TEXT NOT NULL DEFAULT '', country TEXT NOT NULL DEFAULT '', asn TEXT NOT NULL DEFAULT '',
 isp TEXT NOT NULL DEFAULT '', client TEXT NOT NULL DEFAULT '', source TEXT NOT NULL DEFAULT 'dht',
 lat REAL NOT NULL DEFAULT 0, lon REAL NOT NULL DEFAULT 0,
 last_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, hit_count INTEGER NOT NULL DEFAULT 1
)`); err != nil {
		return fmt.Errorf("create peers table: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO peers(id,ip,port,info_hash,country,asn,isp,client,source,lat,lon,last_seen,hit_count)
 SELECT id,ip,port,info_hash,country,asn,isp,client,source,lat,lon,last_seen,hit_count FROM peers_legacy`); err != nil {
		return fmt.Errorf("copy peers: %w", err)
	}
	if _, err := tx.Exec(`DROP TABLE peers_legacy`); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
