package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

func (db *DB) InsertTorrent(t *Torrent) error {
	filesJSON := t.FilesJSON
	if filesJSON == "" {
		files := t.Files
		if files == nil {
			files = []File{}
		}
		encoded, err := json.Marshal(files)
		if err != nil {
			return fmt.Errorf("encode files: %w", err)
		}
		filesJSON = string(encoded)
	}
	_, err := db.Exec(`
INSERT INTO torrents(info_hash,name,size,piece_count,files_json,storage_path,metadata_at)
VALUES(?,?,?,?,?,?,?)
ON CONFLICT(info_hash) DO UPDATE SET
 name=CASE WHEN excluded.name<>'' THEN excluded.name ELSE torrents.name END,
 size=CASE WHEN excluded.metadata_at IS NOT NULL THEN excluded.size ELSE torrents.size END,
 piece_count=CASE WHEN excluded.metadata_at IS NOT NULL THEN excluded.piece_count ELSE torrents.piece_count END,
 files_json=CASE WHEN excluded.metadata_at IS NOT NULL THEN excluded.files_json ELSE torrents.files_json END,
 storage_path=CASE WHEN excluded.storage_path<>'' THEN excluded.storage_path ELSE torrents.storage_path END,
 metadata_at=COALESCE(excluded.metadata_at,torrents.metadata_at), updated_at=CURRENT_TIMESTAMP`,
		t.InfoHash, t.Name, t.Size, t.PieceCount, filesJSON, t.StoragePath, t.MetadataAt)
	return err
}

func scanTorrent(scanner interface{ Scan(...any) error }) (*Torrent, error) {
	t := &Torrent{}
	var metadataAt sql.NullTime
	if err := scanner.Scan(&t.InfoHash, &t.Name, &t.Size, &t.PieceCount, &t.FilesJSON,
		&t.StoragePath, &metadataAt, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, err
	}
	if metadataAt.Valid {
		t.MetadataAt = &metadataAt.Time
		t.MetadataFetched = true
	}
	if err := json.Unmarshal([]byte(t.FilesJSON), &t.Files); err != nil {
		t.Files = []File{}
	}
	if t.Files == nil {
		t.Files = []File{}
	}
	return t, nil
}

const torrentColumns = `info_hash,name,size,piece_count,files_json,storage_path,metadata_at,created_at,updated_at`

func (db *DB) GetTorrent(infoHash string) (*Torrent, error) {
	t, err := scanTorrent(db.QueryRow(`SELECT `+torrentColumns+` FROM torrents WHERE info_hash=?`, strings.ToLower(infoHash)))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return t, err
}

func (db *DB) SearchTorrents(query string, limit, offset int) ([]Torrent, int, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	pattern := "%" + query + "%"
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM torrents WHERE name LIKE ? OR info_hash LIKE ?`, pattern, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := db.Query(`SELECT `+torrentColumns+` FROM torrents
 WHERE name LIKE ? OR info_hash LIKE ? ORDER BY updated_at DESC LIMIT ? OFFSET ?`, pattern, pattern, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	torrents := []Torrent{}
	for rows.Next() {
		t, err := scanTorrent(rows)
		if err != nil {
			return nil, 0, err
		}
		torrents = append(torrents, *t)
	}
	return torrents, total, rows.Err()
}

func (db *DB) ListHashes(limit int) ([]string, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	rows, err := db.Query(`SELECT info_hash FROM torrents WHERE length(info_hash)=40 ORDER BY updated_at ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hashes := []string{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}
	return hashes, rows.Err()
}
