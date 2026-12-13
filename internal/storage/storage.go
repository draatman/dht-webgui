package storage

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Storage struct {
	path   string
	shards int
}

func New(path string, shards int) (*Storage, error) {
	if shards < 1 || shards > 256 {
		return nil, fmt.Errorf("shards must be between 1 and 256")
	}
	for i := 0; i < shards; i++ {
		if err := os.MkdirAll(filepath.Join(path, fmt.Sprintf("%d", i)), 0755); err != nil {
			return nil, fmt.Errorf("create shard %d: %w", i, err)
		}
	}
	return &Storage{path: path, shards: shards}, nil
}

func validHash(infoHash string) bool {
	if len(infoHash) != 40 && len(infoHash) != 64 {
		return false
	}
	_, err := hex.DecodeString(infoHash)
	return err == nil
}

func (s *Storage) Path(infoHash string) (string, error) {
	infoHash = strings.ToLower(infoHash)
	if !validHash(infoHash) {
		return "", fmt.Errorf("invalid infohash")
	}
	first, _ := hex.DecodeString(infoHash[:2])
	return filepath.Join(s.path, fmt.Sprintf("%d", int(first[0])%s.shards), infoHash+".torrent"), nil
}

// Save atomically writes metadata so readers never observe a partial torrent.
func (s *Storage) Save(infoHash string, data []byte) error {
	path, err := s.Path(infoHash)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".metadata-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func (s *Storage) Load(infoHash string) ([]byte, error) {
	path, err := s.Path(infoHash)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (s *Storage) Open(infoHash string) (*os.File, error) {
	path, err := s.Path(infoHash)
	if err != nil {
		return nil, err
	}
	return os.Open(path)
}

func (s *Storage) Exists(infoHash string) bool {
	path, err := s.Path(infoHash)
	if err != nil {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (s *Storage) List() ([]string, error) {
	files := []string{}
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

// DownloadInfo describes a locally stored .torrent metadata archive.
type DownloadInfo struct {
	InfoHash string `json:"info_hash"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Path     string `json:"path"`
}

// GetDownloads returns all locally archived .torrent files as download entries.
func (s *Storage) GetDownloads() ([]DownloadInfo, error) {
	files, err := s.List()
	if err != nil {
		return nil, err
	}
	downloads := make([]DownloadInfo, 0, len(files))
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ".torrent")
		info, statErr := os.Stat(f)
		var size int64
		if statErr == nil {
			size = info.Size()
		}
		downloads = append(downloads, DownloadInfo{
			InfoHash: strings.ToLower(base),
			Name:     base + ".torrent",
			Size:     size,
			Path:     f,
		})
	}
	return downloads, nil
}
