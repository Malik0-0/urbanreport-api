package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"urbanreport-api/models"
	"urbanreport-api/services"
)

type IssueHandler struct {
	Service *services.IssueService
}

func NewIssueHandler(s *services.IssueService) *IssueHandler {
	return &IssueHandler{Service: s}
}

func (h *IssueHandler) Create(c *gin.Context) {
	userIDStr := c.GetString("user_id")
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}
	uid, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	title := c.PostForm("title")
	description := c.PostForm("description")
	categoryIDStr := c.PostForm("category_id")
	latStr := c.PostForm("latitude")
	lonStr := c.PostForm("longitude")

	if title == "" || description == "" || categoryIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title, description and category_id are required"})
		return
	}
	catID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}
	lat, _ := strconv.ParseFloat(latStr, 64)
	lon, _ := strconv.ParseFloat(lonStr, 64)

	// handle photo
	file, header, err := c.Request.FormFile("photo")
	photoURL := ""
	if err == nil && file != nil {
		defer file.Close()
		uploads := "uploads"
		_ = os.MkdirAll(uploads, 0755)
		fname := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(header.Filename))
		outPath := filepath.Join(uploads, fname)
		out, err := os.Create(outPath)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			photoURL = "/" + outPath
		}
	}

	issue := &models.Issue{
		Title:       title,
		Description: description,
		CategoryID:  catID,
		Latitude:    lat,
		Longitude:   lon,
		PhotoURL:    photoURL,
		CreatedBy:   uid,
	}
	if err := h.Service.Create(issue); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"issue": issue})
}

func (h *IssueHandler) GetMine(c *gin.Context) {
	userIDStr := c.GetString("user_id")
	uid, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	list, err := h.Service.GetByUser(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"issues": list})
}

func (h *IssueHandler) GetAll(c *gin.Context) {
	list, err := h.Service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"issues": list})
}

func (h *IssueHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	i, err := h.Service.Issues.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"issue": i})
}

func (h *IssueHandler) UpdateStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	status := models.IssueStatus(req.Status)
	if status != models.StatusSubmitted && status != models.StatusInReview && status != models.StatusResolved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	updated, err := h.Service.UpdateStatus(id, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"issue": updated})
}
