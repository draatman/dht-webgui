package geoip

import (
	"fmt"
	"net/netip"
	"os"

	"github.com/oschwald/maxminddb-golang"
)

// maxmindDB wraps a single open MMDB file.
type maxmindDB struct {
	path   string
	reader *maxminddb.Reader
	size   int64
	modMs  int64
}

func openMaxmind(path string) (*maxmindDB, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	reader, err := maxminddb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidDatabase, err)
	}

	return &maxmindDB{
		path:   path,
		reader: reader,
		size:   stat.Size(),
		modMs:  stat.ModTime().UnixMilli(),
	}, nil
}

func (m *maxmindDB) close() {
	if m != nil && m.reader != nil {
		_ = m.reader.Close()
	}
}

func (m *maxmindDB) info(role string) FileInfo {
	return FileInfo{
		Role:      role,
		Path:      m.path,
		Name:      filepathBase(m.path),
		Found:     true,
		BuildTime: int64(m.reader.Metadata.BuildEpoch),
		Networks:  uint64(m.reader.Metadata.NodeCount),
		SizeBytes: m.size,
		ModTime:   m.modMs,
	}
}

// cityRecord mirrors the GeoLite2-City / DB-IP City schema.
type cityRecord struct {
	City struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"city"`
	Subdivisions []struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
	Country struct {
		ISOCode string            `maxminddb:"iso_code"`
		Names   map[string]string `maxminddb:"names"`
	} `maxminddb:"country"`
	RegisteredCountry struct {
		ISOCode string            `maxminddb:"iso_code"`
		Names   map[string]string `maxminddb:"names"`
	} `maxminddb:"registered_country"`
	Location struct {
		Latitude  float64 `maxminddb:"latitude"`
		Longitude float64 `maxminddb:"longitude"`
		TimeZone  string  `maxminddb:"time_zone"`
	} `maxminddb:"location"`
}

// asnRecord mirrors the GeoLite2-ASN / DB-IP ASN schema.
type asnRecord struct {
	AutonomousSystemNumber       uint   `maxminddb:"autonomous_system_number"`
	AutonomousSystemOrganization string `maxminddb:"autonomous_system_organization"`
}

func (m *maxmindDB) lookupCity(ip netip.Addr, loc *Location) bool {
	var rec cityRecord
	if err := m.reader.Lookup(ip.AsSlice(), &rec); err != nil {
		return false
	}

	countryCode := rec.Country.ISOCode
	if countryCode == "" {
		countryCode = rec.RegisteredCountry.ISOCode
	}

	if countryCode == "" && rec.Location.TimeZone == "" && len(rec.Subdivisions) == 0 {
		return false
	}

	loc.CountryCode = countryCode
	loc.CountryName = firstEnglishName(rec.Country.Names)
	if loc.CountryName == "" {
		loc.CountryName = firstEnglishName(rec.RegisteredCountry.Names)
	}

	if len(rec.Subdivisions) > 0 {
		loc.Region = firstEnglishName(rec.Subdivisions[0].Names)
	}

	loc.City = firstEnglishName(rec.City.Names)
	loc.Latitude = rec.Location.Latitude
	loc.Longitude = rec.Location.Longitude
	loc.Timezone = rec.Location.TimeZone

	return true
}

func (m *maxmindDB) lookupCountry(ip netip.Addr, loc *Location) bool {
	var rec cityRecord
	if err := m.reader.Lookup(ip.AsSlice(), &rec); err != nil {
		return false
	}

	countryCode := rec.Country.ISOCode
	name := firstEnglishName(rec.Country.Names)
	if countryCode == "" {
		countryCode = rec.RegisteredCountry.ISOCode
		name = firstEnglishName(rec.RegisteredCountry.Names)
	}

	if countryCode == "" {
		return false
	}

	loc.CountryCode = countryCode
	loc.CountryName = name

	return true
}

func (m *maxmindDB) lookupASN(ip netip.Addr, loc *Location) bool {
	var rec asnRecord
	if err := m.reader.Lookup(ip.AsSlice(), &rec); err != nil {
		return false
	}

	if rec.AutonomousSystemNumber == 0 && rec.AutonomousSystemOrganization == "" {
		return false
	}

	loc.ASN = rec.AutonomousSystemNumber
	loc.ASNOrg = rec.AutonomousSystemOrganization
	loc.ISP = rec.AutonomousSystemOrganization

	return true
}
