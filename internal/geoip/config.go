package geoip

// Config controls the offline GeoIP loader.
type Config struct {
	// Directory is the folder scanned for .mmdb files. Relative paths are
	// resolved against the process working directory.
	Directory string
	// CacheCapacity is the maximum number of cached network prefixes.
	CacheCapacity int
	// Disabled turns off GeoIP resolution entirely (all lookups return
	// "not found"). Useful when no databases are available.
	Disabled bool
	// Watch enables hot-reloading when files change on disk.
	Watch bool
}

func NewDefaultConfig() Config {
	return Config{
		Directory:     "./data/geoip",
		CacheCapacity: defaultCacheCapacity,
		Disabled:      false,
		Watch:         true,
	}
}
