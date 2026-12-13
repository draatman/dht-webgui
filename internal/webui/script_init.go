package webui

const scriptInit = `
function initEvents(){const source=new EventSource('/live-log');source.onmessage=e=>{try{const data=JSON.parse(e.data);if(data.type!=='heartbeat')addLog(data.type+': '+data.message)}catch(_){}};source.onerror=()=>addLog('stream reconnecting…')}
document.getElementById('search-form').addEventListener('submit',searchTorrents);
initMap();initEvents();refreshStats();refreshPeers();searchTorrents();
setInterval(refreshStats,2000);setInterval(refreshPeers,10000);setInterval(refreshMap,10000);setInterval(searchTorrents,30000);
`
