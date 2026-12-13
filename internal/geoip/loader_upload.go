package geoip

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Upload atomically writes an uploaded database for role and hot-reloads.
func (l *loader) Upload(role string, r io.Reader) (string, error) {
	var target string

	switch strings.ToLower(strings.TrimSpace(role)) {
	case "city":
		target = filepath.Join(l.dir, "GeoLite2-City.mmdb")
	case "asn", "isp":
		target = filepath.Join(l.dir, "GeoLite2-ASN.mmdb")
	case "country":
		target = filepath.Join(l.dir, "GeoLite2-Country.mmdb")
	default:
		return "", ErrUnknownRole
	}

	tmp, err := os.CreateTemp(l.dir, "upload-*"+uploadSuffix)
	if err != nil {
		return "", fmt.Errorf("geoip: create temp: %w", err)
	}

	tmpName := tmp.Name()

	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}

	if _, copyErr := io.Copy(tmp, r); copyErr != nil {
		cleanup()

		return "", fmt.Errorf("geoip: write upload: %w", copyErr)
	}

	if closeErr := tmp.Close(); closeErr != nil {
		_ = os.Remove(tmpName)

		return "", fmt.Errorf("geoip: close upload: %w", closeErr)
	}

	// Validate before replacing the live file.
	if valErr := maxmindOpenCheck(tmpName, strings.ToLower(strings.TrimSpace(role))); valErr != nil {
		_ = os.Remove(tmpName)

		return "", valErr
	}

	if chmodErr := os.Chmod(tmpName, 0o644); chmodErr != nil {
		_ = os.Remove(tmpName)

		return "", fmt.Errorf("geoip: set database permissions: %w", chmodErr)
	}

	if renameErr := os.Rename(tmpName, target); renameErr != nil {
		_ = os.Remove(tmpName)

		return "", fmt.Errorf("geoip: replace %s: %w", target, renameErr)
	}

	if reloadErr := l.Reload(); reloadErr != nil {
		return target, reloadErr
	}

	return target, nil
}

func maxmindOpenCheck(path, role string) error {
	db, err := openMaxmind(path)
	if err != nil {
		return err
	}

	defer db.close()
	dbType := strings.ToLower(db.reader.Metadata.DatabaseType)
	if role == "isp" {
		role = "asn"
	}
	if !strings.Contains(dbType, role) {
		return fmt.Errorf("%w: database type %q does not match %s", ErrInvalidDatabase, db.reader.Metadata.DatabaseType, role)
	}

	return nil
}

// Start begins watching the directory for new or changed databases.
func (l *loader) Start() {
	if !l.watchEnabled {
		return
	}

	l.watchOnce.Do(func() {
		stop := make(chan struct{})
		l.watchOnceLock.Lock()
		l.watcherStop = stop
		l.watchOnceLock.Unlock()

		go l.watch(stop)
	})
}

// Stop stops the directory watcher.
func (l *loader) Stop() {
	l.watchOnceLock.Lock()
	stop := l.watcherStop
	l.watcherStop = nil
	l.watchOnceLock.Unlock()

	if stop != nil {
		close(stop)
	}
}

func (l *loader) signature() string {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return ""
	}

	var b strings.Builder

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".mmdb") {
			continue
		}

		info, infoErr := e.Info()
		if infoErr != nil {
			continue
		}

		fmt.Fprintf(&b, "%s:%d:%d;", e.Name(), info.Size(), info.ModTime().UnixNano())
	}

	return b.String()
}

func (l *loader) watch(stop <-chan struct{}) {
	lastSignature := ""
	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			sig := l.signature()
			if sig == lastSignature {
				continue
			}

			lastSignature = sig

			if err := l.Reload(); err != nil {
				log.Printf("geoip: watcher reload error: %v", err)
			}
		}
	}
}
