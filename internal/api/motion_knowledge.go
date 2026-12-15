package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/knowledge"
	"github.com/gin-gonic/gin"
)

func (h *Handlers) ListMotionKnowledgeCandidates(c *gin.Context) {
	items, err := h.knowledge.List(c.Request.Context(), strings.TrimSpace(c.Query("status")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"candidates": items})
}

func (h *Handlers) CreateMotionKnowledgeCandidate(c *gin.Context) {
	var in knowledge.Input
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.knowledge.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handlers) SetMotionKnowledgeCandidateStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.knowledge.SetStatus(c.Request.Context(), c.Param("id"), strings.TrimSpace(body.Status))
	if errors.Is(err, knowledge.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Immediately sync approved knowledge cache so disabled/rejected changes take effect right away.
	h.syncApprovedMotionKnowledge(c)
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) UpdateMotionKnowledgeCandidateMetadata(c *gin.Context) {
	var upd knowledge.MetadataUpdate
	if err := c.ShouldBindJSON(&upd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.knowledge.UpdateMetadata(c.Request.Context(), c.Param("id"), upd)
	if errors.Is(err, knowledge.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.syncApprovedMotionKnowledge(c)
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) RollbackMotionKnowledgeCandidate(c *gin.Context) {
	item, err := h.knowledge.Rollback(c.Request.Context(), c.Param("id"))
	if errors.Is(err, knowledge.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Immediately invalidate rolled-back candidate from in-memory retrieval cache.
	h.syncApprovedMotionKnowledge(c)
	c.JSON(http.StatusOK, item)
}
