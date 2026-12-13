package tracker

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/draatman/bitmagnet-extended/internal/database"
	"github.com/draatman/bitmagnet-extended/internal/events"
	"go.uber.org/zap"
)

type Config struct {
	URLs     []string
	Interval time.Duration
	Timeout  time.Duration
	DB       *database.DB
	Logger   *zap.SugaredLogger
	Events   *events.Broker
}

type Scraper struct {
	cfg    Config
	client *http.Client
}

type scrapeInfo struct {
	Complete   int `bencode:"complete"`
	Incomplete int `bencode:"incomplete"`
	Downloaded int `bencode:"downloaded"`
}
type scrapeResponse struct {
	Files   map[string]scrapeInfo `bencode:"files"`
	Failure string                `bencode:"failure reason"`
}

func New(cfg Config) *Scraper {
	if cfg.Interval <= 0 {
		cfg.Interval = 30 * time.Minute
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = zap.NewNop().Sugar()
	}
	return &Scraper{cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}}
}

func (s *Scraper) Start(ctx context.Context) {
	ticker := time.NewTicker(s.cfg.Interval)
	defer ticker.Stop()
	for {
		s.runOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Scraper) runOnce(ctx context.Context) {
	hashes, err := s.cfg.DB.ListHashes(40)
	if err != nil || len(hashes) == 0 {
		return
	}
	for _, trackerURL := range s.cfg.URLs {
		if ctx.Err() != nil {
			return
		}
		count, err := s.scrape(ctx, trackerURL, hashes)
		if err != nil {
			s.cfg.Logger.Debugf("tracker scrape %s: %v", trackerURL, err)
			continue
		}
		message := fmt.Sprintf("tracker scrape %s: %d torrents", trackerURL, count)
		s.cfg.Logger.Info(message)
		if s.cfg.Events != nil {
			s.cfg.Events.Publish("tracker", message, nil)
		}
	}
}

func scrapeURL(raw string, hashes []string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("only HTTP(S) trackers are supported")
	}
	if !strings.HasSuffix(u.Path, "/announce") {
		return "", fmt.Errorf("tracker URL must end in /announce")
	}
	u.Path = strings.TrimSuffix(u.Path, "/announce") + "/scrape"
	query := u.Query()
	for _, hash := range hashes {
		decoded, err := hex.DecodeString(hash)
		if err == nil && len(decoded) == 20 {
			query.Add("info_hash", string(decoded))
		}
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}

func (s *Scraper) scrape(ctx context.Context, trackerURL string, hashes []string) (int, error) {
	requestURL, err := scrapeURL(trackerURL, hashes)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "bitmagnet-extended/1.1")
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("HTTP %s", resp.Status)
	}
	var decoded scrapeResponse
	if err := bencode.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&decoded); err != nil {
		return 0, err
	}
	if decoded.Failure != "" {
		return 0, fmt.Errorf("tracker: %s", decoded.Failure)
	}
	count := 0
	for raw, info := range decoded.Files {
		if len(raw) != 20 {
			continue
		}
		hash := hex.EncodeToString([]byte(raw))
		if err := s.cfg.DB.RecordTrackerScrape(trackerURL, hash, info.Complete, info.Incomplete, info.Downloaded); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
