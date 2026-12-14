// Package geoip loads MaxMind / DB-IP MMDB databases offline and resolves IP
// addresses to country, city, coordinates, timezone and ASN/ISP information.
//
// Files are discovered in a directory (default ./data/geoip) using well-known
// names, and are hot-reloaded when they change on disk or are replaced via the
// web UI uploader.
package geoip

import (
	"errors"
	"io"
	"net/netip"
	"sync"
	"time"
)

// Location is the resolved geographic and network information for an IP.
type Location struct {
	Found       bool    `json:"found"`
	CountryCode string  `json:"countryCode,omitempty"`
	CountryName string  `json:"countryName,omitempty"`
	Region      string  `json:"region,omitempty"`
	City        string  `json:"city,omitempty"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	Timezone    string  `json:"timezone,omitempty"`
	ASN         uint    `json:"asn,omitempty"`
	ASNOrg      string  `json:"asnOrg,omitempty"`
	ISP         string  `json:"isp,omitempty"`
}

// FileInfo describes a single loaded (or missing) MMDB file.
type FileInfo struct {
	// Role is one of "city", "asn" or "country".
	Role string `json:"role"`
	// Path is the absolute path of the file on disk.
	Path string `json:"path"`
	// Name is the base file name.
	Name string `json:"name"`
	// Found indicates whether a file matching the role was loaded.
	Found bool `json:"found"`
	// BuildTime is the database build epoch reported by the MMDB metadata.
	BuildTime int64 `json:"buildTime,omitempty"`
	// Networks is the number of networks (rows) in the database.
	Networks uint64 `json:"networks,omitempty"`
	// SizeBytes is the size of the file on disk.
	SizeBytes int64 `json:"sizeBytes,omitempty"`
	// ModTime is the file modification time (unix milliseconds).
	ModTime int64  `json:"modTime,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Status is a snapshot of everything the loader currently knows.
type Status struct {
	// Directory is where the loader looks for files.
	Directory string `json:"directory"`
	// UpdatedAt is when the status was last refreshed (unix milliseconds).
	UpdatedAt int64 `json:"updatedAt"`
	// City and ASN resolve flags, useful for a simple "ready" banner.
	CityReady    bool `json:"cityReady"`
	ASNReady     bool `json:"asnReady"`
	CountryReady bool `json:"countryReady"`
	// ReloadCount counts successful reloads since process start.
	ReloadCount uint64 `json:"reloadCount"`
	// LastError is the most recent reload error, if any.
	LastError string `json:"lastError,omitempty"`
	// Files is the list of per-role file information.
	Files []FileInfo `json:"files"`
	// CountryNames maps ISO country codes to English names.
	CountryNames map[string]string `json:"countryNames,omitempty"`
	// CacheSize is the number of cached IP lookups.
	CacheSize int `json:"cacheSize"`
	// CacheHits and CacheMisses are cumulative counters.
	CacheHits   uint64 `json:"cacheHits"`
	CacheMisses uint64 `json:"cacheMisses"`
}

// Loader is the interface consumed by the rest of the application.
type Loader interface {
	// Lookup resolves the given IP address. It returns a zero value with
	// Found=false when the IP is not covered by any loaded database.
	Lookup(ip netip.Addr) Location
	// Status returns a snapshot of the currently loaded databases.
	Status() Status
	// Reload forces a reload of all databases from disk.
	Reload() error
	// Start begins watching the directory for changes.
	Start()
	// Stop stops the watcher.
	Stop()
	// Upload writes new database bytes for a role ("city", "asn", "country")
	// and hot-reloads. It returns the written path.
	Upload(role string, r io.Reader) (string, error)
}

var (
	// ErrUnknownRole is returned when an upload references an unknown role.
	ErrUnknownRole = errors.New("unknown geoip role")
	// ErrInvalidDatabase is returned when an uploaded file is not a valid MMDB.
	ErrInvalidDatabase = errors.New("invalid mmdb database")
)

func nowMillis() int64 {
	return time.Now().UnixMilli()
}

type loader struct {
	dir          string
	cache        *locationCache
	disabled     bool
	watchEnabled bool
	reloadMu     sync.Mutex
	mu           sync.RWMutex
	city         *maxmindDB
	asn          *maxmindDB
	country      *maxmindDB
	status       Status

	watcherStop   chan struct{}
	watchOnce     sync.Once
	watchOnceLock sync.Mutex
}
