package tracker

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"gorm.io/gorm"
)

// Scrape scrapes a single infohash against all enabled trackers.
func (m *manager) Scrape(infoHash string) ([]TorrentTrackerScrape, error) {
	raw, err := decodeInfoHash(infoHash)
	if err != nil {
		return nil, err
	}

	var ih [20]byte
	copy(ih[:], raw)

	list, err := m.List()
	if err != nil {
		return nil, err
	}

	results := make([]TorrentTrackerScrape, 0, len(list))

	for _, t := range list {
		if t.Status != "enabled" {
			continue
		}

		res := m.scrapeOne(context.Background(), t, ih)
		results = append(results, res)
		if err := m.persistScrape(infoHash, res); err != nil {
			return nil, fmt.Errorf("persist tracker scrape: %w", err)
		}
	}

	return results, nil
}

func (m *manager) scrapeOne(ctx context.Context, t Tracker, infohash [20]byte) TorrentTrackerScrape {
	ctx, cancel := context.WithTimeout(ctx, m.requestTimeout())
	defer cancel()

	var res ScrapeResult

	var scrapeErr error

	switch ParseScheme(t.URL) {
	case SchemeUDP:
		res, scrapeErr = m.udp.scrape(ctx, t.URL, infohash)
	case SchemeHTTP, SchemeHTTPS:
		res, scrapeErr = m.http.scrape(ctx, t.URL, infohash)
	default:
		scrapeErr = ErrUnsupportedScheme
	}

	out := TorrentTrackerScrape{
		TrackerID: t.ID,
		URL:       t.URL,
		Label:     t.Label,
		Seeders:   int(res.Complete),
		Leechers:  int(res.Incomplete),
		Completed: int(res.Downloaded),
		ScrapedAt: time.Now().UnixMilli(),
	}

	if scrapeErr != nil {
		out.Error = scrapeErr.Error()
	}

	return out
}

func (m *manager) persistScrape(infoHash string, res TorrentTrackerScrape) error {
	db, err := m.gorm()
	if err != nil {
		return err
	}

	raw, err := decodeInfoHash(infoHash)
	if err != nil {
		return err
	}

	var errVal any
	if res.Error != "" {
		errVal = res.Error
	}

	now := time.Now()

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
insert into tracker_scrapes (tracker_id, info_hash, seeders, leechers, completed, peers_found, error, scraped_at)
select ?, t.info_hash, ?, ?, ?, ?, ?, ?
from torrents t where t.info_hash = ?
on conflict (tracker_id, info_hash) do update set
  seeders = excluded.seeders, leechers = excluded.leechers, completed = excluded.completed,
  peers_found = excluded.peers_found, error = excluded.error, scraped_at = excluded.scraped_at`,
			res.TrackerID, res.Seeders, res.Leechers, res.Completed, res.PeersFound, errVal,
			now, raw).Error; err != nil {
			return err
		}

		return tx.Exec(`update trackers set last_scraped_at = ?, last_error = ?, updated_at = ? where id = ?`,
			now, errVal, now, res.TrackerID).Error
	})
}

// Peers queries enabled trackers for peers of an infohash, publishing them to
// the event bus so they appear on the live map.
func (m *manager) Peers(infoHash string) ([]Peer, error) {
	raw, err := decodeInfoHash(infoHash)
	if err != nil {
		return nil, err
	}

	var ih [20]byte
	copy(ih[:], raw)

	peerID := randomPeerID()

	list, err := m.List()
	if err != nil {
		return nil, err
	}

	seen := map[string]struct{}{}

	var peers []Peer

	for _, t := range list {
		if t.Status != "enabled" {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), m.requestTimeout())

		var res ScrapeResult

		scheme := ParseScheme(t.URL)
		switch scheme {
		case SchemeUDP:
			res, _ = m.udp.announce(ctx, t.URL, ih, peerID, m.cfg.AnnouncePort, 200)
		case SchemeHTTP, SchemeHTTPS:
			res, _ = m.http.announce(ctx, t.URL, ih, peerID, m.cfg.AnnouncePort, 200)
		}

		cancel()

		for _, p := range res.Peers {
			key := p.IP + ":" + strconv.Itoa(int(p.Port))
			if _, ok := seen[key]; ok {
				continue
			}

			seen[key] = struct{}{}
			peers = append(peers, p)

			if m.events != nil {
				m.events.PublishConnection(events.Connection{
					Time:      time.Now().UnixMilli(),
					Event:     events.EventTrackerPeer,
					Direction: events.DirectionIn,
					Source:    events.SourceTracker,
					Protocol:  string(scheme),
					IP:        p.IP,
					Port:      p.Port,
					InfoHash:  infoHash,
					Tracker:   t.URL,
				})
			}
		}
	}

	return peers, nil
}
