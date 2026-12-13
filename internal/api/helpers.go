package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/netip"
	"time"

	"github.com/gin-gonic/gin"
)

// io_Writer aliases gin's writer so c.Stream callbacks stay readable.
type io_Writer = gin.ResponseWriter

func newSubscriberID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}

	return hex.EncodeToString(b[:])
}

func parseAddr(s string) (netip.Addr, error) {
	return netip.ParseAddr(s)
}

func sseHeaders(c *gin.Context) {
	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(200)
	c.Writer.Flush()
}
