package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) peers(c *gin.Context, mappedOnly bool) {
	peers, err := s.cfg.DB.ListPeers(queryLimit(c, 500, 2000), mappedOnly)
	if err != nil {
		s.cfg.Logger.Errorf("list peers: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list peers"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(peers), "peers": peers})
}

func (s *Server) getPeers(c *gin.Context)    { s.peers(c, false) }
func (s *Server) getPeersMap(c *gin.Context) { s.peers(c, true) }
