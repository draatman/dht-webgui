package tracker

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"strings"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"go.uber.org/zap"
)

// randomPeerID produces a BEP 3 style random 20-byte peer ID.
func randomPeerID() [20]byte {
	var id [20]byte

	copy(id[:], "-GT0001-")

	if _, err := rand.Read(id[8:]); err != nil {
		for i := 8; i < 20; i++ {
			id[i] = byte('0' + i%10)
		}
	}

	return id
}

// Start begins the periodic scrape loop and seeds default trackers.
func (m *manager) Start() {
	m.startMu.Lock()
	defer m.startMu.Unlock()

	if m.started {
		return
	}

	m.started = true

	go m.seedDefaults()

	if !m.cfg.Enabled {
		return
	}

	go m.loop()
}

// Stop halts the periodic scrape loop.
func (m *manager) Stop() {
	m.stopOnce.Do(func() {
		close(m.stop)
	})
}

func (m *manager) seedDefaults() {
	// Give the database a moment to finish migrations on first boot.
	time.Sleep(10 * time.Second)

	if _, _, err := m.Import(m.cfg.DefaultTrackers, "default"); err != nil {
		m.logger.Warnf("failed to seed default trackers: %v", err)
	}
}

func (m *manager) loop() {
	interval := time.Hour
	if d, err := time.ParseDuration(m.cfg.ScrapeInterval); err == nil && d > 0 {
		interval = d
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Initial pass shortly after start.
	select {
	case <-time.After(2 * time.Minute):
		m.cycle()
	case <-m.stop:
		return
	}

	for {
		select {
		case <-m.stop:
			return
		case <-ticker.C:
			m.cycle()
		}
	}
}

// cycle scrapes a batch of recently discovered torrents against all trackers.
func (m *manager) cycle() {
	db, err := m.gorm()
	if err != nil {
		return
	}

	limit := m.cfg.TorrentsPerCycle
	if limit <= 0 {
		limit = 200
	}

	var hashes []string

	if err := db.Raw(`
select encode(info_hash, 'hex') from torrents
where private = false
order by created_at desc
limit ?`, limit).Scan(&hashes).Error; err != nil {
		m.logger.Debugf("scrape cycle query failed: %v", err)

		return
	}

	m.logger.Infof("scraping %d torrents across enabled trackers", len(hashes))

	for _, h := range hashes {
		select {
		case <-m.stop:
			return
		default:
		}

		if _, err := m.Scrape(h); err != nil {
			m.logger.Warnf("scrape cycle failed for infohash %s: %v", h, err)
			continue
		}
	}
}

// ImportFromTorrents scans the torrent archive directory for .torrent files and
// registers any trackers found in their announce lists.
func (m *manager) ImportFromTorrents() (int, error) {
	patterns := []string{
		filepath.Join("data", "torrents", "*.torrent"),
		filepath.Join("data", "archives", "*.torrent"),
		filepath.Join("torrents", "*.torrent"),
	}

	urls := map[string]struct{}{}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		for _, path := range matches {
			for _, u := range trackersFromTorrentFile(path) {
				urls[u] = struct{}{}
			}
		}
	}

	list := make([]string, 0, len(urls))
	for u := range urls {
		list = append(list, u)
	}

	added, _, err := m.Import(list, "imported")
	if err != nil {
		return added, err
	}

	m.logger.Infof("imported %d trackers from %d .torrent files", added, len(urls))

	return added, nil
}

func trackersFromTorrentFile(path string) []string {
	data, err := readFileLimited(path, 8<<20)
	if err != nil {
		return nil
	}

	var meta struct {
		Announce     string     `bencode:"announce"`
		AnnounceList [][]string `bencode:"announce-list"`
	}

	if err := bencode.Unmarshal(data, &meta); err != nil {
		return nil
	}

	var urls []string

	if meta.Announce != "" {
		urls = append(urls, meta.Announce)
	}

	for _, tier := range meta.AnnounceList {
		urls = append(urls, tier...)
	}

	out := make([]string, 0, len(urls))
	for _, u := range urls {
		u = strings.TrimSpace(u)
		if ValidTrackerURL(u) {
			out = append(out, u)
		}
	}

	return out
}

var _ = hex.EncodeToString
var _ = context.Background
var _ = zap.String
