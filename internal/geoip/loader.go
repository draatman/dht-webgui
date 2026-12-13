package geoip

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Candidate file names, in priority order, for each role.
var (
	cityFileNames    = []string{"GeoLite2-City.mmdb", "dbip-city-lite.mmdb", "GeoLite2-Country.mmdb", "dbip-country-lite.mmdb"}
	asnFileNames     = []string{"GeoLite2-ASN.mmdb", "dbip-asn-lite.mmdb"}
	countryFileNames = []string{"GeoLite2-Country.mmdb", "dbip-country-lite.mmdb"}
)

const (
	watchInterval = 3 * time.Second
	uploadSuffix  = ".upload"
)

// New creates a new offline GeoIP loader rooted at cfg.Directory. It loads any
// databases present immediately; missing databases simply resolve to "not
// found".
func New(cfg Config) (Loader, error) {
	abs, err := filepath.Abs(cfg.Directory)
	if err != nil {
		return nil, fmt.Errorf("geoip: resolve dir: %w", err)
	}

	if mkErr := os.MkdirAll(abs, 0o755); mkErr != nil {
		return nil, fmt.Errorf("geoip: create dir: %w", mkErr)
	}

	l := &loader{
		dir:      abs,
		cache:    newLocationCache(cfg.CacheCapacity),
		disabled: cfg.Disabled,
	}

	l.watchEnabled = cfg.Watch

	l.status = Status{
		Directory:    abs,
		CountryNames: map[string]string{},
	}

	if cfg.Disabled {
		l.status.LastError = "geoip disabled by configuration"
		return l, nil
	}

	// A failure to load at startup is not fatal: the app runs with unknown
	// geography until files are dropped in and the watcher picks them up.
	if reloadErr := l.Reload(); reloadErr != nil {
		l.status.LastError = reloadErr.Error()
	}

	return l, nil
}

// MainDBFileNames returns the canonical file names accepted by the loader, for
// use in the web UI uploader help text.
func MainDBFileNames() []string {
	return append(append([]string{}, cityFileNames...), asnFileNames...)
}

func resolveFile(dir string, names []string) string {
	for _, name := range names {
		candidate := filepath.Join(dir, name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}

	return ""
}
