package database

func (db *DB) UpsertPeer(p *Peer) error {
	if p.Source == "" {
		p.Source = "dht"
	}
	_, err := db.Exec(`
INSERT INTO peers(ip,port,info_hash,country,asn,isp,client,source,lat,lon,last_seen,hit_count)
VALUES(?,?,?,?,?,?,?,?,?,?,CURRENT_TIMESTAMP,1)
ON CONFLICT(ip,port,info_hash,source) DO UPDATE SET
 last_seen=CURRENT_TIMESTAMP, hit_count=peers.hit_count+1,
 country=COALESCE(NULLIF(excluded.country,''),peers.country),
 asn=COALESCE(NULLIF(excluded.asn,''),peers.asn), isp=COALESCE(NULLIF(excluded.isp,''),peers.isp),
 client=COALESCE(NULLIF(excluded.client,''),peers.client),
 lat=CASE WHEN excluded.lat<>0 OR excluded.lon<>0 THEN excluded.lat ELSE peers.lat END,
 lon=CASE WHEN excluded.lat<>0 OR excluded.lon<>0 THEN excluded.lon ELSE peers.lon END`,
		p.IP, p.Port, p.InfoHash, p.Country, p.ASN, p.ISP, p.Client, p.Source, p.Lat, p.Lon)
	return err
}

func scanPeers(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}, mappedOnly bool) ([]Peer, error) {
	defer func() {
		if closer, ok := rows.(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}()
	peers := []Peer{}
	for rows.Next() {
		var p Peer
		if err := rows.Scan(&p.IP, &p.Port, &p.InfoHash, &p.Country, &p.ASN, &p.ISP, &p.Client, &p.Source,
			&p.Lat, &p.Lon, &p.LastSeen, &p.HitCount); err != nil {
			return nil, err
		}
		if !mappedOnly || p.Lat != 0 || p.Lon != 0 {
			peers = append(peers, p)
		}
	}
	return peers, rows.Err()
}

const peerColumns = `ip,port,info_hash,country,asn,isp,client,source,lat,lon,last_seen,hit_count`

func (db *DB) ListPeers(limit int, mappedOnly bool) ([]Peer, error) {
	if limit < 1 || limit > 2000 {
		limit = 500
	}
	where := ""
	if mappedOnly {
		where = "WHERE lat<>0 OR lon<>0"
	}
	rows, err := db.Query(`SELECT `+peerColumns+` FROM peers `+where+` ORDER BY last_seen DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	return scanPeers(rows, mappedOnly)
}

func (db *DB) GetPeersForMap(limit int) ([]Peer, error) { return db.ListPeers(limit, true) }

// ListDHTNodes returns peers observed as DHT routing nodes (source starts with "dht_node").
func (db *DB) ListDHTNodes(limit int) ([]Peer, error) {
	if limit < 1 || limit > 2000 {
		limit = 200
	}
	rows, err := db.Query(`SELECT `+peerColumns+` FROM peers WHERE source LIKE 'dht_node%' ORDER BY hit_count DESC, last_seen DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	return scanPeers(rows, false)
}

// CountBySource returns counts grouped by peer source for the log/ticker summary.
func (db *DB) CountBySource() (map[string]int, error) {
	rows, err := db.Query(`SELECT source, COUNT(*) FROM peers GROUP BY source`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var source string
		var count int
		if err := rows.Scan(&source, &count); err != nil {
			return nil, err
		}
		out[source] = count
	}
	return out, rows.Err()
}
