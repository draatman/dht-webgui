package webui

const indexHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>DHT WebGUI</title>
<script src="https://unpkg.com/maplibre-gl@3.6.2/dist/maplibre-gl.js"></script>
<link href="https://unpkg.com/maplibre-gl@3.6.2/dist/maplibre-gl.css" rel="stylesheet">
<script src="https://unpkg.com/deck.gl@8.9.36/dist.min.js"></script><style>` + styleCSS + `</style></head>
<body><header><h1>DHT WEBGUI <span>BITMAGNET EXTENDED</span></h1><div class="stats">
<div>ROUTING <b id="routing">0</b></div><div>QPS <b id="qps">0</b></div><div>IH/MIN <b id="ihpm">0</b></div>
<div>METADATA <b id="metadata">0</b></div><div>ATTEMPTS <b id="attempts">0</b></div><div>FAILURES <b id="failures">0</b></div>
<div>TORRENTS <b id="torrents">0</b></div><div>PEERS <b id="peers">0</b></div></div></header>
<main><aside><section><h2>INDEX SEARCH</h2><form id="search-form"><input id="search" placeholder="Name or 40-char infohash" autocomplete="off"><button>SEARCH</button></form>
<div id="results" class="results"></div></section><section id="details"><h2>TORRENT DETAILS</h2><p class="muted">Select an indexed torrent.</p></section>
<section><h2>RECENT CONNECTIONS <span id="peer-total"></span></h2><div id="peer-list" class="peers"></div></section></aside>
<section class="map-area"><div id="map"></div><div class="map-label">LIVE PEER / CLIENT MAP <span id="mapped">0 located</span></div>
<div class="log-panel"><h2>LIVE CRAWLER STREAM</h2><div id="log"></div></div></section></main>
<script>` + scriptCore + scriptMap + scriptInit + `</script></body></html>`
