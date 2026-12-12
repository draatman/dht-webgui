package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

type Storage struct {
	path   string
	shards int
}

func New(path string, shards int) (*Storage, error) {
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage dir: %w", err)
	}
	for i := 0; i < shards; i++ {
		if err := os.MkdirAll(filepath.Join(path, fmt.Sprintf("%d", i)), 0755); err != nil {
			return nil, fmt.Errorf("failed to create shard %d: %w", i, err)
		}
	}
	return &Storage{path: path, shards: shards}, nil
}

func (s *Storage) shardDir(infoHash string) string {
	if len(infoHash) == 0 {
		return filepath.Join(s.path, "0")
	}
	shard := int(infoHash[0]) % s.shards
	return filepath.Join(s.path, fmt.Sprintf("%d", shard))
}

func (s *Storage) Save(infoHash, name string, data []byte) error {
	dir := s.shardDir(infoHash)
	filename := fmt.Sprintf("%s.%s.torrent", name, infoHash[:8])
	path := filepath.Join(dir, filename)
	return os.WriteFile(path, data, 0644)
}

func (s *Storage) Load(infoHash, name string) ([]byte, error) {
	dir := s.shardDir(infoHash)
	filename := fmt.Sprintf("%s.%s.torrent", name, infoHash[:8])
	path := filepath.Join(dir, filename)
	return os.ReadFile(path)
}

func (s *Storage) Path(infoHash, name string) string {
	dir := s.shardDir(infoHash)
	filename := fmt.Sprintf("%s.%s.torrent", name, infoHash[:8])
	return filepath.Join(dir, filename)
}

func (s *Storage) List() ([]string, error) {
	var files []string
	err := filepath.Walk(s.path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".torrent" {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}