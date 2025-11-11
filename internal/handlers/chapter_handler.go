package handlers

import (
	"net/http"
	"strconv"

	"server/internal/usecases"

	"github.com/gin-gonic/gin"
)

type ChapterHandler struct {
	uc *usecases.ChapterUseCase
}

func NewChapterHandler(uc *usecases.ChapterUseCase) *ChapterHandler {
	return &ChapterHandler{uc: uc}
}

func (h *ChapterHandler) List(c *gin.Context) {
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	chapters, err := h.uc.List(uint(bookID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list chapters"})
		return
	}
	c.JSON(http.StatusOK, chapters)
}

func (h *ChapterHandler) GetOne(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("chapterId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ch, err := h.uc.Get(uint(chapterID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ch)
}

type ChapterRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}

func (h *ChapterHandler) Create(c *gin.Context) {
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req ChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)
	ch, err := h.uc.Create(usecases.CreateChapterInput{BookID: uint(bookID), UserID: userID, Title: req.Title, Content: req.Content})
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
	c.JSON(http.StatusCreated, ch)
}

func (h *ChapterHandler) Update(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("chapterId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req ChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)
	ch, err := h.uc.Update(usecases.UpdateChapterInput{ChapterID: uint(chapterID), UserID: userID, Title: req.Title, Content: req.Content})
	if err != nil {
		if err.Error() == "chapter not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err.Error() == "forbidden" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, ch)
}

func (h *ChapterHandler) Delete(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("chapterId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	userIDVal, _ := c.Get("userId")
	userID, _ := userIDVal.(uint)
	if err := h.uc.Delete(uint(chapterID), userID); err != nil {
		if err.Error() == "chapter not found" {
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
