package webui

const styleCSS = `
*{box-sizing:border-box}html,body{margin:0;width:100%;height:100%;overflow:hidden;background:#09111f;color:#d7e2f0;font:13px monospace}
header{height:92px;padding:14px 20px;background:#0d1729;border-bottom:1px solid #263756}h1{margin:0 0 14px;color:#66d9ef;letter-spacing:2px;font-size:20px}h1 span{font-size:10px;color:#7184a3}
.stats{display:flex;gap:24px;flex-wrap:wrap}.stats div{color:#7184a3}.stats b{display:block;color:#69db7c;font-size:17px;margin-top:3px}
main{display:flex;height:calc(100% - 92px)}aside{width:430px;min-width:350px;overflow-y:auto;background:#0d1729;border-right:1px solid #263756;padding:14px}section{margin-bottom:16px}h2{font-size:12px;color:#8aa9d1;letter-spacing:1px;margin:4px 0 10px}
form{display:flex;gap:6px}input{min-width:0;flex:1;background:#09111f;border:1px solid #33496c;color:#e7eef8;padding:9px}button,.download{background:#17456b;color:#aee5ff;border:1px solid #2876a8;padding:8px;cursor:pointer;text-decoration:none;display:inline-block}button:hover{background:#21608f}
.results{max-height:300px;overflow:auto;margin-top:8px}.torrent{display:block;width:100%;text-align:left;border:0;border-bottom:1px solid #1e304d;background:transparent;padding:9px 5px;color:#d7e2f0}.torrent:hover{background:#14243c}.name{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.hash{color:#647c9f;font-size:10px;margin-top:4px}.badge{float:right;color:#69db7c}.pending{color:#f2b66d}
#details{word-break:break-word;border-top:1px solid #263756;padding-top:10px}#details ul{list-style:none;padding-left:16px}#details li{padding:3px;color:#aebdd1}.file-size{color:#647c9f}.muted{color:#647c9f}
.peers{max-height:240px;overflow:auto}.peer{padding:6px 3px;border-bottom:1px solid #1e304d;font-size:11px}.peer small{display:block;color:#7184a3;margin-top:3px}.map-area{position:relative;flex:1;margin:0;overflow:hidden}#map{position:absolute;inset:0}.map-label{position:absolute;top:12px;left:12px;background:#0d1729e8;padding:10px;border:1px solid #33496c;color:#66d9ef}.map-label span{color:#8aa9d1;margin-left:12px}
.log-panel{position:absolute;left:12px;right:12px;bottom:12px;height:180px;background:#0d1729ed;border:1px solid #33496c;padding:10px}#log{height:140px;overflow:auto}.log-entry{padding:3px;border-left:2px solid #2876a8;margin:2px;color:#aebdd1}.log-time{color:#647c9f;margin-right:8px}.deck-tooltip{font:11px monospace;white-space:pre-line}
@media(max-width:800px){aside{width:330px;min-width:290px}.stats{gap:12px}header{height:110px}main{height:calc(100% - 110px)}}
`
