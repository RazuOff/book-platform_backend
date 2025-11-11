package handlers

import (
	"net/http"
	"strconv"

	"server/internal/usecases"

	"github.com/gin-gonic/gin"
)

type RatingHandler struct {
	uc *usecases.RatingUseCase
}

func NewRatingHandler(uc *usecases.RatingUseCase) *RatingHandler {
	return &RatingHandler{uc: uc}
}

type SetRatingRequest struct {
	Score int `json:"score" binding:"required,min=1,max=10"`
}

func (h *RatingHandler) SetRating(c *gin.Context) {
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req SetRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	rating, err := h.uc.SetRating(usecases.SetRatingInput{
		UserID: userID,
		BookID: uint(bookID),
		Score:  req.Score,
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rating)
}

func (h *RatingHandler) GetRating(c *gin.Context) {
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	avg, count, err := h.uc.GetAverageScore(uint(bookID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get rating"})
		return
	}

	var userRating *int
	if val, exists := c.Get("userId"); exists {
		userID := val.(uint)
		if r, err := h.uc.GetUserRating(userID, uint(bookID)); err == nil && r != nil {
			userRating = &r.Score
		}
	}

	result := gin.H{
		"average": avg,
		"count":   count,
	}
	if userRating != nil {
		result["userRating"] = gin.H{"score": *userRating}
	}
	c.JSON(http.StatusOK, result)
}
