function r(o,s,i){let t=new Map;for(let e of o)t.set(e.id,e);for(let e of s)t.set(e.id,e);return[...t.values()].sort((e,n)=>n.id-e.id).slice(0,i)}export{r as a};
