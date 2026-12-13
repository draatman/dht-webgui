package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/events"
	"github.com/gin-gonic/gin"
)

// geoDecorate enriches a connection with GeoIP data for the UI.
type geoConnection struct {
	events.Connection
	Geo eventsGeo `json:"geo"`
}

type eventsGeo struct {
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

func (h *handlers) decorate(conn events.Connection) geoConnection {
	out := geoConnection{Connection: conn}

	if h.geoip != nil && conn.IP != "" {
		if ip, err := parseAddr(conn.IP); err == nil {
			loc := h.geoip.Lookup(ip)
			out.Geo = eventsGeo{
				Found:       loc.Found,
				CountryCode: loc.CountryCode,
				CountryName: loc.CountryName,
				Region:      loc.Region,
				City:        loc.City,
				Latitude:    loc.Latitude,
				Longitude:   loc.Longitude,
				Timezone:    loc.Timezone,
				ASN:         loc.ASN,
				ASNOrg:      loc.ASNOrg,
				ISP:         loc.ISP,
			}
		}
	}

	return out
}

// streamConnections streams live connections over SSE.
func (h *handlers) streamConnections(c *gin.Context) {
	ch, unsubscribe := h.events.SubscribeConnections(newSubscriberID())
	defer unsubscribe()

	sseHeaders(c)

	// Send a small burst of recent history so the map/log isn't empty.
	cutoff := time.Now().Add(-2 * time.Minute).UnixMilli()
	for _, conn := range h.events.ConnectionsSince(cutoff, 200) {
		writeSSE(c, "connection", h.decorate(conn))
	}

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case conn, ok := <-ch:
			if !ok {
				return false
			}

			writeSSE(c, "connection", h.decorate(conn))

			return true
		}
	})
}

// streamLogs streams live log/packet entries over SSE.
func (h *handlers) streamLogs(c *gin.Context) {
	ch, unsubscribe := h.events.SubscribeLogs(newSubscriberID())
	defer unsubscribe()

	sseHeaders(c)

	for _, entry := range h.events.Logs(100) {
		writeSSE(c, "log", entry)
	}

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case entry, ok := <-ch:
			if !ok {
				return false
			}

			writeSSE(c, "log", entry)

			return true
		}
	})
}

// listConnections returns recent connections, optionally filtered by IP.
func (h *handlers) listConnections(c *gin.Context) {
	limit := intQuery(c, "limit", 500)
	ip := c.Query("ip")
	infohash := c.Query("infoHash")
	event := c.Query("event")
	protocol := strings.ToLower(c.Query("protocol"))
	source := strings.ToLower(c.Query("source"))
	country := strings.ToUpper(c.Query("country"))
	asn := c.Query("asn")

	conns := h.events.Connections(limit * 4)
	out := make([]geoConnection, 0, limit)

	for _, conn := range conns {
		if ip != "" && conn.IP != ip {
			continue
		}

		if infohash != "" && conn.InfoHash != infohash {
			continue
		}

		if event != "" && conn.Event != event {
			continue
		}
		if protocol != "" && !strings.EqualFold(conn.Protocol, protocol) {
			continue
		}
		if source != "" && !strings.EqualFold(conn.Source, source) {
			continue
		}

		decorated := h.decorate(conn)
		if country != "" && !strings.EqualFold(decorated.Geo.CountryCode, country) {
			continue
		}
		if asn != "" {
			want, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(asn), "as"), 10, 32)
			if err != nil || decorated.Geo.ASN != uint(want) {
				continue
			}
		}

		out = append(out, decorated)

		if len(out) >= limit {
			break
		}
	}

	c.JSON(http.StatusOK, gin.H{"connections": out})
}

// listLogs returns recent log entries.
func (h *handlers) listLogs(c *gin.Context) {
	limit := intQuery(c, "limit", 500)
	c.JSON(http.StatusOK, gin.H{"logs": h.events.Logs(limit)})
}

// getStats returns crawl proof metrics.
func (h *handlers) getStats(c *gin.Context) {
	c.JSON(http.StatusOK, h.events.Stats())
}

// topIPs returns the IPs with the most hits.
func (h *handlers) topIPs(c *gin.Context) {
	limit := intQuery(c, "limit", 20)
	c.JSON(http.StatusOK, gin.H{"ips": h.events.TopIPs(limit)})
}

func intQuery(c *gin.Context, key string, def int) int {
	const maxLimit = 10000
	raw := c.Query(key)
	if raw == "" {
		return def
	}

	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return def
	}

	if v > maxLimit {
		return maxLimit
	}
	return v
}

func writeSSE(c *gin.Context, event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}

	_, _ = fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data)
	c.Writer.Flush()
}
