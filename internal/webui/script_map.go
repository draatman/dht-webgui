package webui

const scriptMap = `
let map,overlay;
function initMap(){map=new maplibregl.Map({container:'map',style:'https://demotiles.maplibre.org/style.json',center:[10,20],zoom:1.25,attributionControl:true});map.addControl(new maplibregl.NavigationControl());map.on('load',()=>{if(deck.MapboxOverlay){overlay=new deck.MapboxOverlay({interleaved:true,layers:[],getTooltip:({object})=>object&&object.ip+':'+object.port+'\n'+(object.country||'?')+' '+(object.asn||'')+' '+(object.isp||'')+'\n'+object.hit_count+' hits · '+object.last_seen});map.addControl(overlay)}refreshMap()})}
async function refreshMap(){try{const data=await api('/api/peers/map?limit=2000');document.getElementById('mapped').textContent=data.count+' located';if(!overlay)return;const layer=new deck.ScatterplotLayer({id:'peers',data:data.peers,getPosition:p=>[p.lon,p.lat],getRadius:p=>Math.min(14,4+Math.sqrt(p.hit_count)),radiusUnits:'pixels',getFillColor:p=>p.source==='announce_peer'?[255,107,107,210]:[77,171,247,210],getLineColor:[255,255,255,180],lineWidthUnits:'pixels',getLineWidth:1,pickable:true,updateTriggers:{getRadius:data.peers.map(p=>p.hit_count).join(',')}});overlay.setProps({layers:[layer]})}catch(e){addLog('map error: '+e.message)}}
`
