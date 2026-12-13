package tracker

import (
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

func unixMsPtr(t *time.Time) int64 {
	if t == nil {
		return 0
	}

	return t.UnixMilli()
}

func strPtr(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// decodeInfoHash turns a 40-char hex string into raw bytes.
func decodeInfoHash(hexHash string) ([]byte, error) {
	raw, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(hexHash)))
	if err != nil {
		return nil, err
	}

	if len(raw) != 20 {
		return nil, errors.New("infohash must be 20 bytes")
	}

	return raw, nil
}
