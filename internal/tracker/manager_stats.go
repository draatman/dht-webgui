package tracker

import (
	"context"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
)

// Stats returns aggregate tracker statistics.
func (m *manager) Stats() (TrackerStats, error) {
	db, err := m.gorm()
	if err != nil {
		return TrackerStats{}, err
	}

	st := TrackerStats{ByScheme: map[string]int{}, UpdatedAt: time.Now().UnixMilli()}

	type agg struct {
		Total      int
		Enabled    int
		Disabled   int
		WithErrors int
		Healthy    int
	}

	var a agg

	if err := db.Raw(`
select count(*) as total,
       count(*) filter (where status = 'enabled') as enabled,
       count(*) filter (where status = 'disabled') as disabled,
       count(*) filter (where last_error is not null and last_error <> '') as with_errors,
       count(*) filter (where status = 'enabled' and last_scraped_at is not null and
         (last_error is null or last_error = '')) as healthy
from trackers`).Scan(&a).Error; err != nil {
		return st, err
	}

	st.Total = a.Total
	st.Enabled = a.Enabled
	st.Disabled = a.Disabled
	st.WithErrors = a.WithErrors

	st.Healthy = a.Healthy

	type schemeRow struct {
		Scheme string
		N      int
	}

	var schemes []schemeRow
	if err := db.Raw(`select scheme, count(*) as n from trackers group by scheme`).Scan(&schemes).Error; err != nil {
		return st, err
	}
	for _, s := range schemes {
		st.ByScheme[s.Scheme] = s.N
	}

	var recent int
	if err := db.Raw(`select count(*) from tracker_scrapes where scraped_at > ?`,
		time.Now().Add(-time.Hour)).Scan(&recent).Error; err != nil {
		return st, err
	}
	st.ScrapesLastHour = recent

	return st, nil
}

// TorrentTrackers returns per-tracker scrape stats for one torrent.
func (m *manager) TorrentTrackers(infoHash string) ([]TorrentTrackerScrape, error) {
	raw, err := decodeInfoHash(infoHash)
	if err != nil {
		return nil, err
	}

	db, err := m.gorm()
	if err != nil {
		return nil, err
	}

	type row struct {
		TrackerID  int64
		URL        string
		Label      *string
		Seeders    *int
		Leechers   *int
		Completed  *int
		PeersFound *int
		Error      *string
		ScrapedAt  time.Time
	}

	var rows []row

	if err := db.Raw(`
select s.tracker_id, t.url, t.label, s.seeders, s.leechers, s.completed,
       s.peers_found, s.error, s.scraped_at
from tracker_scrapes s
join trackers t on t.id = s.tracker_id
where s.info_hash = ?
order by s.seeders desc nulls last`, raw).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]TorrentTrackerScrape, 0, len(rows))
	for _, r := range rows {
		out = append(out, TorrentTrackerScrape{
			TrackerID:  r.TrackerID,
			URL:        r.URL,
			Label:      strPtr(r.Label),
			Seeders:    intPtr(r.Seeders),
			Leechers:   intPtr(r.Leechers),
			Completed:  intPtr(r.Completed),
			PeersFound: intPtr(r.PeersFound),
			Error:      strPtr(r.Error),
			ScrapedAt:  r.ScrapedAt.UnixMilli(),
		})
	}

	return out, nil
}

func intPtr(v *int) int {
	if v == nil {
		return 0
	}

	return *v
}

func (m *manager) requestTimeout() time.Duration {
	if d, err := time.ParseDuration(m.cfg.RequestTimeout); err == nil && d > 0 {
		return d
	}

	return 10 * time.Second
}

var _ = context.Background
var _ = events.EventTrackerPeer
