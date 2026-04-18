package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	port "dift_userinfo_go/user-order-history/internal/interface/http"
)

type OrderHandler struct {
	querySvc port.OrderQueryService
}

func NewOrderHandler(
	querySvc port.OrderQueryService,
) *OrderHandler {
	return &OrderHandler{querySvc: querySvc}
}

func (h *OrderHandler) GetOrders(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}

	orders, err := h.querySvc.GetByUserID(
		c.Request.Context(),
		userID,
		int32(limit),
		int32(offset),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"limit":   limit,
		"offset":  offset,
		"items":   orders,
	})
}
