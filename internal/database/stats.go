package database

import "time"

func (db *DB) GetStats() (*Stats, error) {
	s := &Stats{}
	if err := db.QueryRow("SELECT COUNT(*) FROM torrents").Scan(&s.TorrentsCount); err != nil {
		return nil, err
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM peers").Scan(&s.PeersCount); err != nil {
		return nil, err
	}
	_ = db.QueryRow(`SELECT routing_nodes,queries_per_sec,infohashes_per_min,metadata_fetches
 FROM dht_stats ORDER BY id DESC LIMIT 1`).Scan(&s.RoutingNodes, &s.QueriesPerSec, &s.InfoHashesPerMin, &s.MetadataFetches)
	return s, nil
}

func (db *DB) RecordStats(routingNodes int, queriesPerSec, infohashesPerMin float64, metadataFetches int64) error {
	_, err := db.Exec(`INSERT INTO dht_stats(routing_nodes,queries_per_sec,infohashes_per_min,metadata_fetches)
 VALUES(?,?,?,?)`, routingNodes, queriesPerSec, infohashesPerMin, metadataFetches)
	return err
}

func (db *DB) RecordTrackerScrape(trackerURL, infoHash string, seeders, leechers, completed int) error {
	_, err := db.Exec(`INSERT INTO tracker_scrapes(tracker_url,info_hash,seeders,leechers,completed,scraped_at)
 VALUES(?,?,?,?,?,CURRENT_TIMESTAMP) ON CONFLICT(tracker_url,info_hash) DO UPDATE SET
 seeders=excluded.seeders,leechers=excluded.leechers,completed=excluded.completed,scraped_at=CURRENT_TIMESTAMP`,
		trackerURL, infoHash, seeders, leechers, completed)
	return err
}

type TrackerScrape struct {
	TrackerURL string    `json:"tracker_url"`
	InfoHash   string    `json:"info_hash"`
	Seeders    int       `json:"seeders"`
	Leechers   int       `json:"leechers"`
	Completed  int       `json:"completed"`
	ScrapedAt  time.Time `json:"scraped_at"`
}

func (db *DB) LatestTrackerScrapes(limit int) ([]TrackerScrape, error) {
	if limit < 1 || limit > 500 {
		limit = 100
	}
	rows, err := db.Query(`SELECT tracker_url,info_hash,seeders,leechers,completed,scraped_at
 FROM tracker_scrapes ORDER BY scraped_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []TrackerScrape{}
	for rows.Next() {
		var s TrackerScrape
		if err := rows.Scan(&s.TrackerURL, &s.InfoHash, &s.Seeders, &s.Leechers, &s.Completed, &s.ScrapedAt); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}
