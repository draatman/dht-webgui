package webui

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>DHT WebGUI - BitTorrent Indexer</title>
<script src="https://api.mapbox.com/mapbox-gl-js/v2.15.0/mapbox-gl.js"></script>
<link href="https://api.mapbox.com/mapbox-gl-js/v2.15.0/mapbox-gl.css" rel="stylesheet" />
<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body {
    background: #0d1423;
    color: #e5e5e5;
    font-family: 'Courier New', monospace;
    overflow: hidden;
}
#map {
    position: absolute;
    top: 0; left: 0; right: 0; bottom: 0;
    z-index: 1;
}
#ui {
    position: absolute;
    top: 0; left: 0; right: 0; bottom: 0;
    z-index: 10;
    display: flex;
    flex-direction: column;
}
header {
    background: rgba(13, 20, 35, 0.95);
    border-bottom: 1px solid #1a2339;
    padding: 15px 25px;
    z-index: 20;
}
h1 {
    color: #6ab0f7;
    font-size: 1.5rem;
    letter-spacing: 2px;
    text-transform: uppercase;
}
.status-bar {
    display: flex;
    gap: 30px;
    margin-top: 10px;
    font-size: 0.85rem;
    color: #888;
}
.status-item {
    color: #4caf50;
}
.status-item.warn { color: #ff9800; }
.status-item.error { color: #ff6b6b; }
#content {
    display: flex;
    flex: 1;
    overflow: hidden;
}
#left-panel {
    width: 380px;
    background: rgba(26, 35, 57, 0.95);
    border-right: 1px solid #1a2339;
    overflow-y: auto;
    z-index: 20;
    padding: 20px;
}
#right-panel {
    flex: 1;
    position: relative;
}
.card {
    background: rgba(13, 20, 35, 0.8);
    border: 1px solid #2a3454;
    border-radius: 6px;
    padding: 15px;
    margin-bottom: 20px;
    backdrop-filter: blur(4px);
}
.card h2 {
    color: #6ab0f7;
    font-size: 1rem;
    margin-bottom: 12px;
    text-transform: uppercase;
    letter-spacing: 1px;
}
.endpoint {
    font-family: 'Courier New', monospace;
    color: #ff6b6b;
    margin: 6px 0;
    padding: 8px;
    background: #0d1423;
    border-radius: 4px;
    font-size: 0.8rem;
}
.param { color: #4ecdc4; }
table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.8rem;
}
th, td {
    text-align: left;
    padding: 6px;
    border-bottom: 1px solid #1a2339;
}
th { color: #6ab0f7; }
tr:hover { background: rgba(42, 52, 84, 0.5); }
#live-log {
    font-size: 0.75rem;
    height: 200px;
    overflow-y: auto;
    background: #0d1423;
    padding: 10px;
    border-radius: 4px;
    border: 1px solid #1a2339;
}
.log-entry {
    margin: 4px 0;
    padding: 4px;
    border-left: 2px solid #4caf50;
    padding-left: 8px;
}
.log-time { color: #888; margin-right: 8px; }
#live-map-panel {
    position: absolute;
    bottom: 20px;
    left: 50%;
    transform: translateX(-50%);
    width: 600px;
    max-width: 90vw;
    background: rgba(13, 20, 35, 0.9);
    border: 1px solid #2a3454;
    border-radius: 6px;
    padding: 15px;
    z-index: 20;
}
#live-map-panel h3 {
    color: #6ab0f7;
    margin-bottom: 10px;
    font-size: 0.9rem;
}
.map-container {
    height: 250px;
    border-radius: 4px;
    overflow: hidden;
    border: 1px solid #2a3454;
}
.peer-count {
    color: #4caf50;
    font-weight: bold;
}
</style>
</head>
<body>
<div id="map"></div>

<div id="ui">
<header>
<h1>DHT WebGUI Indexer</h1>
<div class="status-bar">
<div class="status-item">Torrents: <span id="stat-torrents">0</span></div>
<div class="status-item">Peers: <span id="stat-peers">0</span></div>
<div class="status-item warn">Routing: <span id="stat-routing">0</span></div>
<div class="status-item">QPS: <span id="stat-qps">0</span></div>
<div class="status-item">IH/Min: <span id="stat-ihpm">0</span></div>
<div class="status-item">Meta: <span id="stat-meta">0</span></div>
</div>
</header>

<div id="content">
<div id="left-panel">
<div class="card">
<h2>API Endpoints</h2>
<div class="endpoint">GET <span class="param">/api/torrents</span></div>
<div class="endpoint">GET <span class="param">/api/torrents/:infohash</span></div>
<div class="endpoint">GET <span class="param">/api/stats</span></div>
<div class="endpoint">GET <span class="param">/api/peers</span></div>
<div class="endpoint">GET <span class="param">/api/peers/map</span></div>
</div>

<div class="card">
<h2>DHT Configuration</h2>
<p><strong>Bind:</strong> 0.0.0.0:6881</p>
<p><strong>IPv6:</strong> Enabled</p>
<p><strong>Protocol:</strong> DHT (Kademlia)</p>
<p><strong>Storage:</strong> SQLite WAL</p>
<p><strong>Shards:</strong> 5</p>
</div>

<div class="card">
<h2>Live Log</h2>
<div id="live-log"></div>
</div>
</div>

<div id="right-panel">
<div id="live-map-panel">
<h3>Live Peer Map</h3>
<div class="peer-count" id="map-peer-count">0 peers on map</div>
<div class="map-container" id="live-map"></div>
</div>
</div>
</div>
</div>

<script>
mapboxgl.accessToken = 'demo-token';
let map;
let statsInterval;

function initMap() {
    map = new mapboxgl.Map({
        container: 'map',
        style: 'https://demotiles.maplibre.org/style.json',
        center: [0, 20],
        zoom: 1.2
    });
}

async function fetchStats() {
    try {
        const res = await fetch('/live-stats');
        const data = await res.json();
        document.getElementById('stat-torrents').textContent = data.torrents_count || 0;
        document.getElementById('stat-peers').textContent = data.peers_count || 0;
        document.getElementById('stat-routing').textContent = data.routing_nodes || 0;
        document.getElementById('stat-qps').textContent = (data.queries_per_sec || 0).toFixed(2);
        document.getElementById('stat-ihpm').textContent = (data.infohashes_per_min || 0).toFixed(2);
        document.getElementById('stat-meta').textContent = data.metadata_fetches || 0;
    } catch(e) {
        console.error('Stats fetch error:', e);
    }
}

async function fetchMapPeers() {
    try {
        const res = await fetch('/api/peers/map?limit=500');
        const data = await res.json();
        const peers = data.peers || [];
        document.getElementById('map-peer-count').textContent = peers.length + ' peers on map';

        peers.forEach(function(p) {
            if (p.lat && p.lon) {
                var el = document.createElement('div');
                el.style.width = Math.min(20, 6 + p.hit_count) + 'px';
                el.style.height = Math.min(20, 6 + p.hit_count) + 'px';
                el.style.background = 'rgba(255, 107, 107, 0.8)';
                el.style.borderRadius = '50%';
                el.style.border = '2px solid white';

                var popupContent = '<strong>IP:</strong> ' + p.IP + ':' + p.Port + '<br>' +
                    '<strong>Hash:</strong> ' + p.InfoHash.substring(0, 12) + '...<br>' +
                    '<strong>Country:</strong> ' + (p.Country || '?') + '<br>' +
                    '<strong>ISP:</strong> ' + (p.ISP || '?') + '<br>' +
                    '<strong>Hits:</strong> ' + p.HitCount;

                new mapboxgl.Marker(el)
                    .setLngLat([p.lon, p.lat])
                    .setPopup(new mapboxgl.Popup().setHTML(popupContent))
                    .addTo(map);
            }
        });
        addLogEntry('Map updated: ' + peers.length + ' peers');
    } catch(e) {
        console.error('Map peers fetch error:', e);
    }
}

function addLogEntry(msg) {
    var log = document.getElementById('live-log');
    var entry = document.createElement('div');
    entry.className = 'log-entry';
    var now = new Date();
    var time = now.toLocaleTimeString('en-US', {hour12: false});
    entry.innerHTML = '<span class="log-time">[' + time + ']</span>' + msg;
    log.appendChild(entry);
    log.scrollTop = log.scrollHeight;
}

function initEventSource() {
    var evtSource = new EventSource('/live-log');
    evtSource.onmessage = function(e) {
        var data = JSON.parse(e.data);
        if (data.type === 'connected') {
            addLogEntry(data.message);
        }
    };
    evtSource.onerror = function() {
        evtSource.close();
        setTimeout(initEventSource, 5000);
    };
}

document.addEventListener('DOMContentLoaded', function() {
    initMap();
    fetchStats();
    fetchMapPeers();
    statsInterval = setInterval(function() {
        fetchStats();
        fetchMapPeers();
    }, 5000);
    initEventSource();
});
</script>
</body>
</html>`