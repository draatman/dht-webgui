package geoip

import (
	"bytes"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

// writeCityDB writes a minimal but valid GeoLite2-City-shaped MMDB.
func writeCityDB(t *testing.T, path string) {
	t.Helper()

	w, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-City",
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatalf("new writer: %v", err)
	}

	rec := map[string]any{
		"country": map[string]any{
			"iso_code": "NL",
			"names":    map[string]string{"en": "Netherlands"},
		},
		"subdivisions": []any{
			map[string]any{"names": map[string]string{"en": "North Holland"}},
		},
		"city": map[string]any{
			"names": map[string]string{"en": "Amsterdam"},
		},
		"location": map[string]any{
			"latitude":  52.374,
			"longitude": 4.8897,
			"time_zone": "Europe/Amsterdam",
		},
	}

	network := netip.MustParsePrefix("145.0.0.0/8")
	_, ipnet, _ := net.ParseCIDR(network.String())
	if err := w.Insert(ipnet, toMMDBMap(rec)); err != nil {
		t.Fatalf("insert city: %v", err)
	}

	writeTree(t, w, path)
}

// writeASNDB writes a minimal but valid GeoLite2-ASN-shaped MMDB.
func writeASNDB(t *testing.T, path string) {
	t.Helper()

	w, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-ASN",
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatalf("new writer: %v", err)
	}

	rec := map[string]any{
		"autonomous_system_number":       uint(64500),
		"autonomous_system_organization": "Example ISP B.V.",
	}

	network := netip.MustParsePrefix("145.0.0.0/8")
	_, ipnet, _ := net.ParseCIDR(network.String())
	if err := w.Insert(ipnet, toMMDBMap(rec)); err != nil {
		t.Fatalf("insert asn: %v", err)
	}

	writeTree(t, w, path)
}

func writeTree(t *testing.T, w *mmdbwriter.Tree, path string) {
	t.Helper()

	var buf bytes.Buffer
	if _, err := w.WriteTo(&buf); err != nil {
		t.Fatalf("write mmdb: %v", err)
	}

	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func TestLoaderLookupCityAndASN(t *testing.T) {
	dir := t.TempDir()

	writeCityDB(t, filepath.Join(dir, "GeoLite2-City.mmdb"))
	writeASNDB(t, filepath.Join(dir, "GeoLite2-ASN.mmdb"))

	l, err := New(Config{Directory: dir, CacheCapacity: 100, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	loc := l.Lookup(netip.MustParseAddr("145.100.1.1"))
	if !loc.Found {
		t.Fatalf("expected found location, got %+v", loc)
	}

	if loc.CountryCode != "NL" {
		t.Errorf("country code: got %q want NL", loc.CountryCode)
	}

	if loc.City != "Amsterdam" {
		t.Errorf("city: got %q want Amsterdam", loc.City)
	}

	if loc.Region != "North Holland" {
		t.Errorf("region: got %q", loc.Region)
	}

	if loc.Timezone != "Europe/Amsterdam" {
		t.Errorf("timezone: got %q", loc.Timezone)
	}

	if loc.ASN != 64500 {
		t.Errorf("asn: got %d want 64500", loc.ASN)
	}

	if loc.ISP != "Example ISP B.V." {
		t.Errorf("isp: got %q", loc.ISP)
	}

	// Second lookup of the same /24 must be served from cache.
	loc2 := l.Lookup(netip.MustParseAddr("145.100.1.200"))
	if loc2.City != loc.City {
		t.Errorf("cached lookup mismatch: %+v vs %+v", loc2, loc)
	}

	st := l.Status()
	if !st.CityReady || !st.ASNReady {
		t.Errorf("status not ready: %+v", st)
	}

	if st.CacheHits == 0 {
		t.Errorf("expected cache hits > 0")
	}
}

func TestLoaderMissingDBs(t *testing.T) {
	dir := t.TempDir()

	l, err := New(Config{Directory: dir, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	loc := l.Lookup(netip.MustParseAddr("8.8.8.8"))
	if loc.Found {
		t.Errorf("expected not found for empty DB, got %+v", loc)
	}

	st := l.Status()
	if st.CityReady || st.ASNReady {
		t.Errorf("expected not ready: %+v", st)
	}
}

func TestLoaderPrivateNetwork(t *testing.T) {
	dir := t.TempDir()

	l, err := New(Config{Directory: dir, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	loc := l.Lookup(netip.MustParseAddr("192.168.1.10"))
	if !loc.Found || loc.City != "LAN" {
		t.Errorf("private addr: got %+v", loc)
	}
}

func TestLoaderUploadHotReload(t *testing.T) {
	dir := t.TempDir()

	l, err := New(Config{Directory: dir, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	// Prepare a city db in a temp location, then upload its bytes.
	srcDir := t.TempDir()
	src := filepath.Join(srcDir, "city.mmdb")
	writeCityDB(t, src)

	f, err := os.Open(src)
	if err != nil {
		t.Fatalf("open src: %v", err)
	}
	defer f.Close()

	path, err := l.Upload("city", f)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}

	if filepath.Base(path) != "GeoLite2-City.mmdb" {
		t.Errorf("unexpected upload path %q", path)
	}

	loc := l.Lookup(netip.MustParseAddr("145.5.5.5"))
	if loc.CountryCode != "NL" {
		t.Errorf("after upload: got %+v", loc)
	}

	if _, err := l.Upload("bogus", f); err == nil {
		t.Errorf("expected error for unknown role")
	}
}

// writeCountryDB writes a minimal but valid GeoLite2-Country-shaped MMDB.
func writeCountryDB(t *testing.T, path string) {
	t.Helper()

	w, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatalf("new writer: %v", err)
	}

	rec := map[string]any{
		"country": map[string]any{
			"iso_code": "DE",
			"names":    map[string]string{"en": "Germany"},
		},
	}

	network := netip.MustParsePrefix("85.0.0.0/8")
	_, ipnet, _ := net.ParseCIDR(network.String())
	if err := w.Insert(ipnet, toMMDBMap(rec)); err != nil {
		t.Fatalf("insert country: %v", err)
	}

	writeTree(t, w, path)
}

func TestLoaderCountryDB(t *testing.T) {
	dir := t.TempDir()

	// Only a Country DB, no City DB — the loader uses Country as a City
	// fallback (cityFileNames includes GeoLite2-Country.mmdb), so both
	// cityReady and countryReady will be true. The lookup returns country
	// data but no city/region/coordinates.
	writeCountryDB(t, filepath.Join(dir, "GeoLite2-Country.mmdb"))

	l, err := New(Config{Directory: dir, CacheCapacity: 100, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	st := l.Status()
	if !st.CountryReady {
		t.Error("country should be ready with a Country DB")
	}
	// City role falls back to Country DB file, so cityReady is also true.
	if !st.CityReady {
		t.Error("city should fall back to Country DB when no City DB exists")
	}

	loc := l.Lookup(netip.MustParseAddr("85.100.1.1"))
	if !loc.Found {
		t.Fatalf("expected found location from Country DB, got %+v", loc)
	}
	if loc.CountryCode != "DE" {
		t.Errorf("country code: got %q want DE", loc.CountryCode)
	}
	if loc.CountryName != "Germany" {
		t.Errorf("country name: got %q want Germany", loc.CountryName)
	}
	// Country DB does not provide city data.
	if loc.City != "" {
		t.Errorf("city should be empty from Country-only DB, got %q", loc.City)
	}
}

func TestLoaderCityFallsBackToCountry(t *testing.T) {
	dir := t.TempDir()

	// Both City and Country DBs present; City takes priority for country info.
	writeCityDB(t, filepath.Join(dir, "GeoLite2-City.mmdb"))
	writeCountryDB(t, filepath.Join(dir, "GeoLite2-Country.mmdb"))

	l, err := New(Config{Directory: dir, CacheCapacity: 100, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	st := l.Status()
	if !st.CityReady || !st.CountryReady {
		t.Errorf("both should be ready: %+v", st)
	}

	// IP covered by City DB should use City data.
	loc := l.Lookup(netip.MustParseAddr("145.50.1.1"))
	if loc.CountryCode != "NL" {
		t.Errorf("expected NL from City DB, got %q", loc.CountryCode)
	}

	// IP only covered by Country DB (85.x) should fall back.
	loc2 := l.Lookup(netip.MustParseAddr("85.50.1.1"))
	if loc2.CountryCode != "DE" {
		t.Errorf("expected DE from Country DB fallback, got %q", loc2.CountryCode)
	}
}

func TestLoaderCountryUpload(t *testing.T) {
	dir := t.TempDir()

	l, err := New(Config{Directory: dir, Watch: false})
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}

	srcDir := t.TempDir()
	src := filepath.Join(srcDir, "country.mmdb")
	writeCountryDB(t, src)

	f, err := os.Open(src)
	if err != nil {
		t.Fatalf("open src: %v", err)
	}
	defer f.Close()

	path, err := l.Upload("country", f)
	if err != nil {
		t.Fatalf("upload country: %v", err)
	}

	if filepath.Base(path) != "GeoLite2-Country.mmdb" {
		t.Errorf("unexpected upload path %q", path)
	}

	st := l.Status()
	if !st.CountryReady {
		t.Error("country should be ready after upload")
	}

	loc := l.Lookup(netip.MustParseAddr("85.200.1.1"))
	if loc.CountryCode != "DE" {
		t.Errorf("after country upload: got %+v", loc)
	}
}

func toMMDBMap(in map[string]any) mmdbtype.Map {
	out := make(mmdbtype.Map, len(in))
	for k, v := range in {
		out[mmdbtype.String(k)] = toMMDBVal(v)
	}
	return out
}

func toMMDBVal(v any) mmdbtype.DataType {
	switch val := v.(type) {
	case string:
		return mmdbtype.String(val)
	case uint:
		return mmdbtype.Uint32(val)
	case int:
		return mmdbtype.Uint32(val)
	case float64:
		return mmdbtype.Float64(val)
	case map[string]string:
		m := make(mmdbtype.Map, len(val))
		for mk, mv := range val {
			m[mmdbtype.String(mk)] = mmdbtype.String(mv)
		}
		return m
	case map[string]any:
		return toMMDBMap(val)
	case []any:
		slice := make(mmdbtype.Slice, 0, len(val))
		for _, item := range val {
			slice = append(slice, toMMDBVal(item))
		}
		return slice
	default:
		return mmdbtype.String(fmt.Sprint(val))
	}
}
