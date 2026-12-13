package httpserver

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type rateBucket struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]*rateBucket
}

const maxRateClients = 10000

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: window, clients: make(map[string]*rateBucket)}
}

func (l *rateLimiter) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if l.limit <= 0 {
			c.Next()
			return
		}
		host := c.ClientIP()
		if ip, _, err := net.SplitHostPort(host); err == nil {
			host = ip
		}
		now := time.Now()
		l.mu.Lock()
		bucket := l.clients[host]
		if bucket == nil || !now.Before(bucket.reset) {
			if bucket == nil && len(l.clients) >= maxRateClients {
				for key, existing := range l.clients {
					if !now.Before(existing.reset) {
						delete(l.clients, key)
					}
				}
				if len(l.clients) >= maxRateClients {
					l.mu.Unlock()
					c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limiter capacity reached"})
					return
				}
			}
			bucket = &rateBucket{reset: now.Add(l.window)}
			l.clients[host] = bucket
		}
		bucket.count++
		allowed := bucket.count <= l.limit
		remaining := l.limit - bucket.count
		if remaining < 0 {
			remaining = 0
		}
		l.mu.Unlock()

		c.Header("X-RateLimit-Limit", intString(l.limit))
		c.Header("X-RateLimit-Remaining", intString(remaining))
		if !allowed {
			c.Header("Retry-After", intString(int(l.window.Seconds())))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

func basicAuthMiddleware(username, password, realm string) gin.HandlerFunc {
	usernameBytes := []byte(username)
	passwordBytes := []byte(password)
	if username == "" && password == "" {
		return func(c *gin.Context) { c.Next() }
	}
	if realm == "" {
		realm = "bitmagnet"
	}
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/api/health" {
			c.Next()
			return
		}
		requestUsername, requestPassword, ok := c.Request.BasicAuth()
		usernameMatch := ok && subtle.ConstantTimeCompare([]byte(requestUsername), usernameBytes) == 1
		passwordMatch := ok && subtle.ConstantTimeCompare([]byte(requestPassword), passwordBytes) == 1
		if !usernameMatch || !passwordMatch {
			c.Header("WWW-Authenticate", `Basic realm="`+escapeHeader(realm)+`"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
				!strings.EqualFold(parsed.Host, c.Request.Host) ||
				parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-origin requests are not allowed with basic authentication"})
				return
			}
		}
		c.Next()
	}
}

func auditLogMiddleware(enabled bool, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !enabled {
			c.Next()
			return
		}
		c.Next()
		logger.Info("http request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
			zap.Int("status", c.Writer.Status()),
		)
	}
}

func escapeHeader(value string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value)
}

func intString(value int) string {
	return strconv.Itoa(value)
}
