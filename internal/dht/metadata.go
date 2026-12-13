package dht

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/draatman/bitmagnet-extended/internal/database"
)

func (c *Crawler) runMetadataWorker(ctx context.Context) {
	defer c.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stop:
			return
		case job := <-c.jobs:
			c.seenMu.Lock()
			last := c.metadata[job.hash]
			c.seenMu.Unlock()
			if !last.IsZero() && time.Since(last) < 10*time.Minute {
				continue
			}
			c.seenMu.Lock()
			c.metadata[job.hash] = time.Now()
			c.seenMu.Unlock()
			c.stats.metadataAttempts.Add(1)
			jobCtx, cancel := context.WithTimeout(ctx, c.cfg.MetadataTimeout)
			var err error
			if len(job.peers) == 0 {
				job.peers, err = c.findPeers(jobCtx, job.hash)
			}
			if err == nil && len(job.peers) > 0 {
				_, err = c.fetchMetadata(jobCtx, job.hash, job.peers)
			}
			if err == nil && len(job.peers) == 0 {
				err = fmt.Errorf("no peers returned by DHT")
			}
			cancel()
			if err != nil {
				c.stats.metadataFailures.Add(1)
				c.cfg.Logger.Debugf("metadata %s: %v", job.hash, err)
			}
		}
	}
}

func (c *Crawler) fetchMetadata(ctx context.Context, hash string, peers []torrent.PeerInfo) (*database.Torrent, error) {
	decoded, err := hex.DecodeString(hash)
	if err != nil || len(decoded) != 20 {
		return nil, fmt.Errorf("only 40-character BitTorrent v1 hashes can be fetched by this peer client")
	}
	var id metainfo.Hash
	copy(id[:], decoded)
	t, _ := c.peerClient.AddTorrentInfoHash(id)
	// Don't defer Drop() as it will run after GotInfo fires anyway
	t.AddPeers(peers)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-t.GotInfo():
	}
	mi := t.Metainfo()
	if got := mi.HashInfoBytes().HexString(); got != hash {
		return nil, fmt.Errorf("metadata hash mismatch: got %s", got)
	}
	var buf bytes.Buffer
	if err := mi.Write(&buf); err != nil {
		return nil, fmt.Errorf("encode torrent: %w", err)
	}
	info, err := mi.UnmarshalInfo()
	if err != nil {
		return nil, fmt.Errorf("decode metadata: %w", err)
	}
	files := make([]database.File, 0, len(info.UpvertedFiles()))
	for _, f := range info.UpvertedFiles() {
		name := info.BestName()
		if len(f.Path) > 0 {
			name = strings.Join(f.Path, "/")
		}
		files = append(files, database.File{Path: name, Size: f.Length})
	}
	if err := c.cfg.Store.Save(hash, buf.Bytes()); err != nil {
		return nil, fmt.Errorf("save torrent: %w", err)
	}
	path, _ := c.cfg.Store.Path(hash)
	now := time.Now().UTC()
	result := &database.Torrent{InfoHash: hash, Name: info.BestName(), Size: info.TotalLength(), PieceCount: info.NumPieces(), Files: files, StoragePath: path, MetadataAt: &now}
	if err := c.cfg.DB.InsertTorrent(result); err != nil {
		return nil, fmt.Errorf("index metadata: %w", err)
	}
	result.MetadataFetched = true
	c.stats.metadataFetches.Add(1)
	message := fmt.Sprintf("metadata fetched %s (%s, %d bytes)", hash, result.Name, result.Size)
	c.cfg.Logger.Info(message)
	if c.cfg.Events != nil {
		c.cfg.Events.Publish("metadata", message, result)
	}
	return result, nil
}

func (c *Crawler) hasMetadata(hash string) bool {
	t, err := c.cfg.DB.GetTorrent(hash)
	return err == nil && t != nil && t.MetadataFetched && c.cfg.Store.Exists(hash)
}

// Resolve implements cache-aside lookup for the API: return valid local metadata,
// otherwise discover peers and fetch it through BEP-9 before saving it locally.
func (c *Crawler) Resolve(ctx context.Context, hash string) (*database.Torrent, error) {
	hash = strings.ToLower(hash)
	if c.hasMetadata(hash) {
		return c.cfg.DB.GetTorrent(hash)
	}
	c.stats.metadataAttempts.Add(1)
	peers, err := c.findPeers(ctx, hash)
	if err == nil && len(peers) == 0 {
		err = fmt.Errorf("no peers found")
	}
	var result *database.Torrent
	if err == nil {
		result, err = c.fetchMetadata(ctx, hash, peers)
	}
	if err != nil {
		c.stats.metadataFailures.Add(1)
		return nil, err
	}
	return result, nil
}
