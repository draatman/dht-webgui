package dht

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/rand"
	"net"
	"time"

	adht "github.com/anacrolix/dht/v2"
	"github.com/anacrolix/dht/v2/krpc"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/draatman/bitmagnet-extended/internal/database"
)

func (c *Crawler) runCrawl(ctx context.Context) {
	defer c.wg.Done()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case <-ticker.C:
			if len(c.servers) == 0 {
				continue
			}
			server := c.servers[rand.Intn(len(c.servers))]
			nodes := server.Nodes()
			if len(nodes) == 0 {
				continue
			}
			node := nodes[rand.Intn(len(nodes))]
			go c.sampleNode(ctx, server, node)
		}
	}
}

func (c *Crawler) sampleNode(ctx context.Context, server *adht.Server, node krpc.NodeInfo) {
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	target := krpc.RandomNodeID()
	result := server.Query(queryCtx, adht.NewAddr(node.Addr.UDP()), "sample_infohashes", adht.QueryInput{MsgArgs: krpc.MsgArgs{Target: target}})
	if result.ToError() != nil || result.Reply.R == nil || result.Reply.R.Samples == nil {
		// find_node keeps expanding the routing table on routers without BEP-51.
		_ = server.Query(queryCtx, adht.NewAddr(node.Addr.UDP()), "find_node", adht.QueryInput{MsgArgs: krpc.MsgArgs{Target: target}}).ToError()
		return
	}
	for _, hash := range *result.Reply.R.Samples {
		c.discover(metainfo.Hash(hash), nil)
	}
	result.Reply.R.ForAllNodes(func(n krpc.NodeInfo) { c.recordPeer(n.Addr.IP, n.Addr.Port, "", "dht_node", "") })
}

func (c *Crawler) discover(hash metainfo.Hash, peers []torrent.PeerInfo) {
	if hash.IsZero() {
		return
	}
	key := hash.HexString()
	now := time.Now()
	c.seenMu.Lock()
	if _, ok := c.observed[key]; !ok {
		c.observed[key] = struct{}{}
		c.stats.infoHashes.Add(1)
	}
	if last, ok := c.seen[key]; ok && now.Sub(last) < 2*time.Minute {
		c.seenMu.Unlock()
		return
	}
	c.seen[key] = now
	if len(c.seen) > 100000 {
		for h, t := range c.seen {
			if now.Sub(t) > time.Hour {
				delete(c.seen, h)
			}
		}
	}
	c.seenMu.Unlock()
	if err := c.cfg.DB.InsertTorrent(&database.Torrent{InfoHash: key}); err != nil {
		c.cfg.Logger.Errorf("save discovered hash: %v", err)
		return
	}
	if c.hasMetadata(key) {
		return
	}
	job := metadataJob{hash: key, peers: peers}
	select {
	case c.jobs <- job:
	default:
		c.cfg.Logger.Debugf("metadata queue full for %s", key)
	}
}

func (c *Crawler) findPeers(ctx context.Context, hash string) ([]torrent.PeerInfo, error) {
	decoded, err := hex.DecodeString(hash)
	if err != nil || len(decoded) != 20 {
		return nil, fmt.Errorf("unsupported or invalid v1 infohash")
	}
	var id metainfo.Hash
	copy(id[:], decoded)
	server := c.servers[rand.Intn(len(c.servers))]
	announce, err := server.AnnounceTraversal(id, adht.Scrape())
	if err != nil {
		return nil, err
	}
	defer announce.Close()
	peers := []torrent.PeerInfo{}
	seen := map[string]struct{}{}
	for len(peers) < 100 {
		select {
		case <-ctx.Done():
			return peers, ctx.Err()
		case values, ok := <-announce.Peers:
			if !ok {
				return peers, nil
			}
			c.recordPeer(values.NodeInfo.Addr.IP, values.NodeInfo.Addr.Port, hash, "dht_node", "")
			for _, p := range values.Peers {
				if p.IP == nil || p.Port < 1 || p.Port > 65535 {
					continue
				}
				key := p.String()
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				c.recordPeer(p.IP, p.Port, hash, "get_peers", "")
				peers = append(peers, torrent.PeerInfo{Addr: p.UDP(), Source: torrent.PeerSourceDhtGetPeers})
				if len(peers) >= 100 {
					break
				}
			}
		}
	}
	return peers, nil
}

func (c *Crawler) onQuery(msg *krpc.Msg, source net.Addr) bool {
	c.stats.incomingQueries.Add(1)
	host, portText, err := net.SplitHostPort(source.String())
	if err != nil {
		return true
	}
	port, _ := net.LookupPort("udp", portText)
	ip := net.ParseIP(host)
	hash := ""
	if msg.A != nil && (msg.Q == "get_peers" || msg.Q == "announce_peer") {
		h := metainfo.Hash(msg.A.InfoHash)
		hash = h.HexString()
		c.recordPeer(ip, port, hash, "dht_"+msg.Q, msg.ClientId)
		if msg.Q == "get_peers" {
			c.discover(h, nil)
		}
	} else {
		c.recordPeer(ip, port, "", "dht_node", msg.ClientId)
	}
	return true
}

func (c *Crawler) onAnnouncePeer(hash metainfo.Hash, ip net.IP, port int, portOK bool) {
	if !portOK || port < 1 {
		c.discover(hash, nil)
		return
	}
	c.recordPeer(ip, port, hash.HexString(), "announce_peer", "")
	c.discover(hash, []torrent.PeerInfo{{Addr: &net.TCPAddr{IP: ip, Port: port}, Source: torrent.PeerSourceDhtAnnouncePeer}})
}

func (c *Crawler) recordPeer(ip net.IP, port int, hash, source, client string) {
	if ip == nil || ip.IsUnspecified() {
		return
	}
	p := database.Peer{IP: ip.String(), Port: port, InfoHash: hash, Source: source, Client: client}
	if info := c.cfg.Geo.Lookup(p.IP); info != nil {
		p.Country = info.Country
		p.ASN = info.ASN
		p.ISP = info.ISP
		p.Lat = info.Lat
		p.Lon = info.Lon
	}
	if err := c.cfg.DB.UpsertPeer(&p); err != nil {
		c.cfg.Logger.Errorf("save peer %s: %v", p.IP, err)
	}
}
