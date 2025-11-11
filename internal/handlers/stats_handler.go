package handlers

import (
	"net/http"

	"server/internal/usecases"

	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	statsUseCase *usecases.StatsUseCase
}

func NewStatsHandler(statsUseCase *usecases.StatsUseCase) *StatsHandler {
	return &StatsHandler{statsUseCase: statsUseCase}
}

func (h *StatsHandler) GetMyStats(c *gin.Context) {
	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	stats, err := h.statsUseCase.GetUserStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}
