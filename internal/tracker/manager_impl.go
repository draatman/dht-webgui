package tracker

import (
	"errors"
	"sync"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var ErrTrackerNotFound = errors.New("tracker not found")

type manager struct {
	cfg    Config
	db     lazy.Lazy[*gorm.DB]
	events events.Bus
	logger *zap.SugaredLogger

	udp  *udpClient
	http *httpClient

	stop     chan struct{}
	stopOnce sync.Once
	started  bool
	startMu  sync.Mutex
}

func newManager(cfg Config, db lazy.Lazy[*gorm.DB], bus events.Bus, logger *zap.SugaredLogger) Manager {
	timeout := 10 * time.Second
	if d, err := time.ParseDuration(cfg.RequestTimeout); err == nil && d > 0 {
		timeout = d
	}

	return &manager{
		cfg:    cfg,
		db:     db,
		events: bus,
		logger: logger.Named("tracker"),
		udp:    newUDPClient(timeout),
		http:   newHTTPClient(timeout),
		stop:   make(chan struct{}),
	}
}

func (m *manager) gorm() (*gorm.DB, error) {
	return m.db.Get()
}

// List returns all configured trackers.
func (m *manager) List() ([]Tracker, error) {
	db, err := m.gorm()
	if err != nil {
		return nil, err
	}

	type row struct {
		ID            int64
		URL           string
		Scheme        string
		Status        string
		Origin        string
		Label         *string
		LastScrapedAt *time.Time
		LastError     *string
		CreatedAt     time.Time
		UpdatedAt     time.Time
		ScrapeCount   int
		TorrentCount  int
	}

	var rows []row

	raw := `
select t.id, t.url, t.scheme, t.status, t.origin, t.label,
       t.last_scraped_at, t.last_error, t.created_at, t.updated_at,
       coalesce(s.scrape_count, 0) as scrape_count,
       coalesce(s.torrent_count, 0) as torrent_count
from trackers t
left join (
  select tracker_id, count(*) as scrape_count, count(distinct info_hash) as torrent_count
  from tracker_scrapes group by tracker_id
) s on s.tracker_id = t.id
order by t.created_at asc, t.id asc`

	if err := db.Raw(raw).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]Tracker, 0, len(rows))
	for _, r := range rows {
		t := Tracker{
			ID:            r.ID,
			URL:           r.URL,
			Scheme:        r.Scheme,
			Status:        r.Status,
			Origin:        r.Origin,
			CreatedAt:     unixMs(r.CreatedAt),
			UpdatedAt:     unixMs(r.UpdatedAt),
			ScrapeCount:   r.ScrapeCount,
			TorrentCount:  r.TorrentCount,
			LastScrapedAt: unixMsPtr(r.LastScrapedAt),
			LastError:     strPtr(r.LastError),
			Label:         strPtr(r.Label),
		}
		t.Healthy = t.LastScrapedAt != 0 && t.LastError == "" && t.Status == "enabled"

		out = append(out, t)
	}

	return out, nil
}

// NewManager constructs the tracker manager.
func NewManager(cfg Config, db lazy.Lazy[*gorm.DB], bus events.Bus, logger *zap.SugaredLogger) Manager {
	return newManager(cfg, db, bus, logger)
}
