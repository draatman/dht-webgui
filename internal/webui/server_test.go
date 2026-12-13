package webui

import (
	"strings"
	"testing"
)

func TestUIUsesMapLibreAndRequiredViews(t *testing.T) {
	for _, expected := range []string{"maplibre-gl", "deck.gl", "/api/torrents", "/api/peers/map", "/live-log", "DOWNLOAD .TORRENT", "fileTree"} {
		if !strings.Contains(indexHTML, expected) {
			t.Errorf("UI missing %q", expected)
		}
	}
	if strings.Contains(indexHTML, "demo-token") || strings.Contains(indexHTML, "mapboxgl.accessToken") {
		t.Fatal("UI requires a Mapbox token")
	}
}
