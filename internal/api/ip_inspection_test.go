package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestIPInspectionIncludesHistoryAndDatabaseTorrentDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("a", 40)
	raw, err := decodeHex(hash)
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("select encode\\(info_hash, 'hex'\\).*from torrents where info_hash in").
		WithArgs(raw).
		WillReturnRows(sqlmock.NewRows([]string{"hash", "name", "size", "files_count"}).
			AddRow(hash, "Example", 123, 2))
	bus := events.NewBus()
	defer bus.Stop()
	bus.PublishConnection(events.Connection{IP: "192.0.2.1", InfoHash: hash, Event: events.EventTrackerPeer, Tracker: "udp://tracker.example"})
	bus.PublishConnection(events.Connection{IP: "192.0.2.2", InfoHash: hash})
	bus.SetReverseDNS("192.0.2.1", "example.test")

	h := &handlers{events: bus, db: lazy.New(func() (*gorm.DB, error) { return db, nil }), logger: zap.NewNop().Sugar()}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Params = gin.Params{{Key: "ip", Value: "192.0.2.1"}}
	h.getIP(c)

	var result struct {
		Torrents    []events.TorrentRef `json:"torrents"`
		Connections []events.Connection `json:"connections"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || len(result.Torrents) != 1 || result.Torrents[0].Name != "Example" ||
		result.Torrents[0].Files != 2 || len(result.Connections) != 1 || result.Connections[0].Tracker != "udp://tracker.example" {
		t.Fatalf("unexpected response %d: %s", recorder.Code, recorder.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestIPInspectionReportsTorrentLookupFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := events.NewBus()
	defer bus.Stop()
	bus.PublishConnection(events.Connection{IP: "192.0.2.1", InfoHash: strings.Repeat("a", 40)})
	bus.SetReverseDNS("192.0.2.1", "example.test")
	h := &handlers{events: bus, db: lazy.New(func() (*gorm.DB, error) {
		return nil, errors.New("database unavailable")
	}), logger: zap.NewNop().Sugar()}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Params = gin.Params{{Key: "ip", Value: "192.0.2.1"}}
	h.getIP(c)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "torrentWarning") ||
		!strings.Contains(recorder.Body.String(), strings.Repeat("a", 40)) {
		t.Fatalf("unexpected response %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestIPInspectionPaginatesRetainedHistory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bus := events.NewBus()
	defer bus.Stop()
	for i := 0; i < 205; i++ {
		bus.PublishConnection(events.Connection{IP: "192.0.2.1", InfoHash: fmt.Sprintf("hash-%d", i)})
	}
	bus.SetReverseDNS("192.0.2.1", "example.test")
	h := &handlers{events: bus, logger: zap.NewNop().Sugar()}
	request := func(query string) (*httptest.ResponseRecorder, struct {
		Connections []events.Connection `json:"connections"`
		Torrents    []events.TorrentRef `json:"torrents"`
		NextBefore  uint64              `json:"nextBefore"`
	}) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodGet, "/"+query, nil)
		c.Params = gin.Params{{Key: "ip", Value: "192.0.2.1"}}
		h.getIP(c)
		var result struct {
			Connections []events.Connection `json:"connections"`
			Torrents    []events.TorrentRef `json:"torrents"`
			NextBefore  uint64              `json:"nextBefore"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return recorder, result
	}
	recorder, first := request("")
	if recorder.Code != http.StatusOK || len(first.Connections) != 200 || first.NextBefore == 0 {
		t.Fatalf("unexpected first page: status=%d count=%d cursor=%d", recorder.Code, len(first.Connections), first.NextBefore)
	}
	recorder, second := request(fmt.Sprintf("?before=%d", first.NextBefore))
	if recorder.Code != http.StatusOK || len(second.Connections) != 5 || second.NextBefore != 0 ||
		second.Connections[len(second.Connections)-1].InfoHash != "hash-0" {
		t.Fatalf("unexpected second page: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	foundOldHash := false
	for _, torrent := range second.Torrents {
		foundOldHash = foundOldHash || torrent.InfoHash == "hash-0"
	}
	if !foundOldHash {
		t.Fatal("older torrent association was omitted")
	}
	recorder, _ = request("?before=99999999")
	if recorder.Code != http.StatusGone {
		t.Fatalf("missing cursor status = %d, want 410", recorder.Code)
	}
}
