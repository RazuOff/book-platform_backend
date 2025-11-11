package handlers

import (
	"net/http"
	"strconv"

	"server/internal/domain/models"
	"server/internal/usecases"

	"github.com/gin-gonic/gin"
)

type LibraryHandler struct {
	libraryUseCase *usecases.LibraryUseCase
	ratingUseCase  *usecases.RatingUseCase
}

func NewLibraryHandler(libraryUseCase *usecases.LibraryUseCase, ratingUseCase *usecases.RatingUseCase) *LibraryHandler {
	return &LibraryHandler{libraryUseCase: libraryUseCase, ratingUseCase: ratingUseCase}
}

type LibraryRequest struct {
	BookID uint   `json:"bookId" binding:"required"`
	Status string `json:"status" binding:"required"`
}

func (h *LibraryHandler) AddOrUpdate(c *gin.Context) {
	var req LibraryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	item, err := h.libraryUseCase.AddOrUpdate(usecases.AddOrUpdateLibraryInput{
		UserID: userID,
		BookID: req.BookID,
		Status: req.Status,
	})

	if err != nil {
		if err.Error() == "invalid status" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *LibraryHandler) GetItem(c *gin.Context) {
	bookID, err := strconv.ParseUint(c.Param("bookId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	item, err := h.libraryUseCase.GetItem(userID, uint(bookID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if item == nil {
		c.JSON(http.StatusOK, gin.H{"status": nil})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *LibraryHandler) ListMyLibrary(c *gin.Context) {
	status := c.Query("status")
	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	books, err := h.libraryUseCase.ListMyLibrary(userID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}

	// Add ratings to books
	type BookWithRating struct {
		*models.Book
		Rating *struct {
			Average float64 `json:"average"`
			Count   int     `json:"count"`
		} `json:"rating,omitempty"`
	}

	result := make([]BookWithRating, len(books))
	for i := range books {
		avg, count, _ := h.ratingUseCase.GetAverageScore(books[i].ID)
		result[i] = BookWithRating{Book: &books[i]}
		if count > 0 {
			result[i].Rating = &struct {
				Average float64 `json:"average"`
				Count   int     `json:"count"`
			}{Average: avg, Count: count}
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *LibraryHandler) Remove(c *gin.Context) {
	bookID, err := strconv.ParseUint(c.Param("bookId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	if err := h.libraryUseCase.Remove(userID, uint(bookID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove"})
		return
	}

	c.Status(http.StatusNoContent)
}
