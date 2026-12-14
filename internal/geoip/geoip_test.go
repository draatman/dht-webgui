package geoip

import (
	"bytes"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

// writeCityDB writes a minimal but valid GeoLite2-City-shaped MMDB.
func writeCityDB(t *testing.T, path string) {
	writeGeoDB(t, path, "GeoLite2-City")
}

func writeGeoDB(t *testing.T, path, dbType string) {
	t.Helper()

	w, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            dbType,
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

	// A repeated lookup of the same address must be served from cache.
	loc2 := l.Lookup(netip.MustParseAddr("145.100.1.1"))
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

func TestLookupDistinguishesAddressesInSameSubnet(t *testing.T) {
	dir := t.TempDir()
	w, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType: "GeoLite2-ASN", RecordSize: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		cidr string
		asn  uint
	}{
		{"145.100.1.1/32", 64500},
		{"145.100.1.2/32", 64501},
		{"2606:4700:100::1/128", 64502},
		{"2606:4700:100::2/128", 64503},
	} {
		_, network, err := net.ParseCIDR(entry.cidr)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Insert(network, toMMDBMap(map[string]any{"autonomous_system_number": entry.asn})); err != nil {
			t.Fatal(err)
		}
	}
	writeTree(t, w, filepath.Join(dir, "GeoLite2-ASN.mmdb"))
	l, err := New(Config{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ip   string
		want uint
	}{
		{"145.100.1.1", 64500},
		{"145.100.1.2", 64501},
		{"145.100.1.3", 0},
		{"2606:4700:100::1", 64502},
		{"2606:4700:100::2", 64503},
		{"2606:4700:100::3", 0},
	} {
		if got := l.Lookup(netip.MustParseAddr(tc.ip)).ASN; got != tc.want {
			t.Errorf("%s: ASN = %d, want %d", tc.ip, got, tc.want)
		}
	}
}

func TestFailedReloadPreservesWorkingDatabase(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "GeoLite2-City.mmdb")
	writeCityDB(t, path)
	l, err := New(Config{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}

	// Replace the file, rather than modifying the currently mapped database.
	replacement := filepath.Join(dir, "replacement")
	if err := os.WriteFile(replacement, []byte("invalid database"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	writeASNDB(t, filepath.Join(dir, "GeoLite2-ASN.mmdb"))
	if err := l.Reload(); err == nil {
		t.Fatal("expected reload error")
	}
	if loc := l.Lookup(netip.MustParseAddr("145.5.5.5")); loc.City != "Amsterdam" || loc.ASN != 64500 {
		t.Fatalf("working database was lost: %+v", loc)
	}
	if status := l.Status(); !status.CityReady || !status.ASNReady || status.LastError == "" || status.Files[0].Error == "" {
		t.Fatalf("status should show the retained database and reload error: %+v", status)
	}

	writeCityDB(t, replacement)
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	if err := l.Reload(); err != nil {
		t.Fatalf("reload after restoring valid database: %v", err)
	}
	if status := l.Status(); !status.CityReady || status.LastError != "" || status.Files[0].Error != "" {
		t.Fatalf("status did not recover: %+v", status)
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

func TestCountryFallbackWithoutCity(t *testing.T) {
	dir := t.TempDir()
	writeGeoDB(t, filepath.Join(dir, "GeoLite2-Country.mmdb"), "GeoLite2-Country")
	l, err := New(Config{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}
	st := l.Status()
	if !st.CountryReady || st.CityReady {
		t.Fatalf("incorrect country or city status: %+v", st)
	}
	if loc := l.Lookup(netip.MustParseAddr("145.5.5.5")); loc.CountryCode != "NL" {
		t.Fatalf("country fallback failed: %+v", loc)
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

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Errorf("uploaded database permissions = %04o, want 0644", info.Mode().Perm())
	}

	loc := l.Lookup(netip.MustParseAddr("145.5.5.5"))
	if loc.CountryCode != "NL" {
		t.Errorf("after upload: got %+v", loc)
	}

	if _, err := l.Upload("bogus", f); err == nil {
		t.Errorf("expected error for unknown role")
	}
}

func TestInvalidUploadPreservesDatabase(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "GeoLite2-City.mmdb")
	writeCityDB(t, path)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	l, err := New(Config{Directory: dir, Watch: false})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Upload("city", bytes.NewBufferString("invalid database")); err == nil {
		t.Fatal("expected invalid database error")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("invalid upload replaced the existing database")
	}
	if loc := l.Lookup(netip.MustParseAddr("145.5.5.5")); loc.City != "Amsterdam" {
		t.Fatalf("existing database no longer usable: %+v", loc)
	}
}

func TestUploadWrongDatabaseRolePreservesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "GeoLite2-City.mmdb")
	writeCityDB(t, path)
	asnPath := filepath.Join(t.TempDir(), "asn.mmdb")
	writeASNDB(t, asnPath)
	asn, err := os.Open(asnPath)
	if err != nil {
		t.Fatal(err)
	}
	defer asn.Close()
	l, err := New(Config{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Upload("city", asn); err == nil {
		t.Fatal("expected role mismatch")
	}
	if loc := l.Lookup(netip.MustParseAddr("145.5.5.5")); loc.City != "Amsterdam" {
		t.Fatalf("existing city database lost: %+v", loc)
	}
}

func TestConcurrentLookupAndReload(t *testing.T) {
	dir := t.TempDir()
	writeCityDB(t, filepath.Join(dir, "GeoLite2-City.mmdb"))
	l, err := New(Config{Directory: dir, CacheCapacity: 1})
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			if loc := l.Lookup(netip.MustParseAddr("145.5.5.5")); loc.City != "Amsterdam" {
				t.Errorf("lookup during reload: %+v", loc)
				return
			}
		}
	}()
	for i := 0; i < 100; i++ {
		if err := l.Reload(); err != nil {
			t.Errorf("reload: %v", err)
			break
		}
	}
	wg.Wait()
}

func TestWatcherLoadsAtomicallyReplacedDatabase(t *testing.T) {
	dir := t.TempDir()
	l, err := New(Config{Directory: dir, Watch: true})
	if err != nil {
		t.Fatal(err)
	}
	l.Start()
	defer l.Stop()

	temp := filepath.Join(dir, "GeoLite2-ASN.mmdb.temporary")
	writeASNDB(t, temp)
	if err := os.Rename(temp, filepath.Join(dir, "GeoLite2-ASN.mmdb")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * watchInterval)
	for time.Now().Before(deadline) {
		if l.Status().ASNReady {
			loc := l.Lookup(netip.MustParseAddr("145.5.5.5"))
			if loc.ASN != 64500 {
				t.Fatalf("unexpected ASN after reload: %+v", loc)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("watcher did not load atomically replaced database")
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
