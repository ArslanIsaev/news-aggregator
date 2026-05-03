package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/news-aggregator/internal/service"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler(service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

func (h *SubscriptionHandler) Subscribe(c *gin.Context) {
	var req struct {
		Category string `json:"category" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	sub, err := h.service.Subscribe(userID.(uint), req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать подписку"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": sub})
}

func (h *SubscriptionHandler) Unsubscribe(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный ID"})
		return
	}

	err = h.service.Unsubscribe(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось удалить подписку"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "подписка удалена"})
}

func (h *SubscriptionHandler) GetSubscriptions(c *gin.Context) {
	userID, _ := c.Get("user_id")

	subs, err := h.service.GetUserSubscriptions(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить подписки"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": subs})
}
