package geoip

import (
	"fmt"
	"net/netip"
)

// Reload re-opens all databases from disk and swaps them in atomically.
func (l *loader) Reload() error {
	l.reloadMu.Lock()
	defer l.reloadMu.Unlock()

	cityPath := resolveFile(l.dir, cityFileNames)
	asnPath := resolveFile(l.dir, asnFileNames)
	countryPath := resolveFile(l.dir, countryFileNames)

	var (
		newCity    *maxmindDB
		newASN     *maxmindDB
		newCountry *maxmindDB
		firstErr   error
		files      []FileInfo
	)

	openRole := func(role, path string) *maxmindDB {
		if path == "" {
			files = append(files, FileInfo{Role: role, Found: false})

			return nil
		}

		db, err := openMaxmind(path)
		if err != nil {
			files = append(files, FileInfo{
				Role:  role,
				Path:  path,
				Name:  filepathBase(path),
				Found: false,
				Error: err.Error(),
			})

			if firstErr == nil {
				firstErr = err
			}

			return nil
		}

		files = append(files, db.info(role))

		return db
	}

	newCity = openRole("city", cityPath)
	newASN = openRole("asn", asnPath)
	newCountry = openRole("country", countryPath)

	l.mu.Lock()
	oldCity, oldASN, oldCountry := l.city, l.asn, l.country
	retainOnError := func(index int, old, next *maxmindDB) *maxmindDB {
		if files[index].Error != "" && old != nil {
			reloadError := files[index].Error
			files[index] = old.info(files[index].Role)
			files[index].Error = reloadError
			return old
		}
		return next
	}
	newCity = retainOnError(0, oldCity, newCity)
	newASN = retainOnError(1, oldASN, newASN)
	newCountry = retainOnError(2, oldCountry, newCountry)
	l.city, l.asn, l.country = newCity, newASN, newCountry
	l.cache.reset()
	l.status.Files = files
	l.status.UpdatedAt = nowMillis()
	l.status.CityReady = newCity != nil
	l.status.ASNReady = newASN != nil
	l.status.CountryReady = newCountry != nil
	if firstErr != nil {
		l.status.LastError = firstErr.Error()
	} else {
		l.status.LastError = ""
		l.status.ReloadCount++
	}

	// Lookups hold the read lock while using the mapped databases.
	if oldCity != newCity {
		oldCity.close()
	}
	if oldASN != newASN {
		oldASN.close()
	}
	if oldCountry != newCountry {
		oldCountry.close()
	}
	l.mu.Unlock()

	if firstErr != nil {
		return fmt.Errorf("reload: %w", firstErr)
	}

	return nil
}

// Lookup resolves an IP to its location and network information.
func (l *loader) Lookup(ip netip.Addr) Location {
	if !ip.IsValid() {
		return Location{}
	}

	ip = ip.Unmap()

	if l.disabled {
		return Location{}
	}

	if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return Location{Found: true, CountryCode: "--", CountryName: "Private network", City: "LAN"}
	}

	if cached, ok := l.cache.get(ip); ok {
		return cached
	}

	l.mu.RLock()
	defer l.mu.RUnlock()
	city, asn, country := l.city, l.asn, l.country

	var loc Location

	// Prefer a City database (also supplies country), then fall back to a
	// country-only database.
	if city != nil {
		loc.Found = city.lookupCity(ip, &loc) || loc.Found
	}

	if country != nil && loc.CountryCode == "" {
		loc.Found = country.lookupCountry(ip, &loc) || loc.Found
	}

	if asn != nil {
		loc.Found = asn.lookupASN(ip, &loc) || loc.Found
	}

	l.cache.put(ip, loc)

	return loc
}

// Status returns a snapshot of the loader state.
func (l *loader) Status() Status {
	l.mu.RLock()
	st := l.status
	l.mu.RUnlock()

	size, hits, misses := l.cache.stats()
	st.CacheSize = size
	st.CacheHits = hits
	st.CacheMisses = misses

	if st.UpdatedAt == 0 {
		st.UpdatedAt = nowMillis()
	}

	return st
}
