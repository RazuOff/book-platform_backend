package handlers

import (
	"net/http"
	"strconv"

	"server/internal/domain/models"
	"server/internal/usecases"

	"github.com/gin-gonic/gin"
)

type BookHandler struct {
	bookUseCase   *usecases.BookUseCase
	ratingUseCase *usecases.RatingUseCase
}

func NewBookHandler(bookUseCase *usecases.BookUseCase, ratingUseCase *usecases.RatingUseCase) *BookHandler {
	return &BookHandler{bookUseCase: bookUseCase, ratingUseCase: ratingUseCase}
}

func (h *BookHandler) ListBooks(c *gin.Context) {
	var userID *uint
	if val, exists := c.Get("userId"); exists {
		id := val.(uint)
		userID = &id
	}
	books, err := h.bookUseCase.ListBooks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list books"})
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

func (h *BookHandler) GetBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var userID *uint
	if val, exists := c.Get("userId"); exists {
		uid := val.(uint)
		userID = &uid
	}

	book, err := h.bookUseCase.GetBook(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	c.JSON(http.StatusOK, book)
}

type BookRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	CoverURL    string `json:"coverUrl"`
	FileURL     string `json:"fileUrl"`
	Genre       string `json:"genre"`
	Visibility  string `json:"visibility"`
	Content     string `json:"content"`
}

func (h *BookHandler) CreateBook(c *gin.Context) {
	var req BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	book, err := h.bookUseCase.CreateBook(usecases.CreateBookInput{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		CoverURL:    req.CoverURL,
		FileURL:     req.FileURL,
		Genre:       req.Genre,
		Visibility:  req.Visibility,
		Content:     req.Content,
	})

	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, book)
}

func (h *BookHandler) UpdateBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	book, err := h.bookUseCase.UpdateBook(usecases.UpdateBookInput{
		BookID:      uint(id),
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		CoverURL:    req.CoverURL,
		FileURL:     req.FileURL,
		Genre:       req.Genre,
		Visibility:  req.Visibility,
		Content:     req.Content,
	})

	if err != nil {
		if err.Error() == "book not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err.Error() == "forbidden" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, book)
}

func (h *BookHandler) DeleteBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	if err := h.bookUseCase.DeleteBook(uint(id), userID); err != nil {
		if err.Error() == "book not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err.Error() == "forbidden" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *BookHandler) ListMyBooks(c *gin.Context) {
	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)

	books, err := h.bookUseCase.ListMyBooks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list books"})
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

func (h *BookHandler) GetPopularBooks(c *gin.Context) {
	books, err := h.bookUseCase.GetPopularBooks(20, 7) // top 20 books with most ratings in last 7 days
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get popular books"})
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

func (h *BookHandler) GetNewBooks(c *gin.Context) {
	books, err := h.bookUseCase.GetNewBooks(7) // books created in last 7 days
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get new books"})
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

func (h *BookHandler) ListUserBooks(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	books, err := h.bookUseCase.ListMyBooks(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list books"})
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
