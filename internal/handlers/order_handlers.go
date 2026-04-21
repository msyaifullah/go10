package handlers

import (
	"net/http"

	"loan-service/internal/services"
	"loan-service/pkg/logger"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService services.OrderServiceInterface
	logger       *logger.Logger
}

func NewOrderHandler(orderService services.OrderServiceInterface, logger *logger.Logger) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		logger:       logger,
	}
}

func (h *OrderHandler) GetPurchasedOrder(c *gin.Context) {
	// We expect ssoid and orderid as query parameters
	ssoID := c.Query("ssoid")
	orderID := c.Query("orderid")

	if ssoID == "" || orderID == "" {
		h.logger.Error("Missing required parameters", map[string]interface{}{
			"ssoid":   ssoID,
			"orderid": orderID,
		})
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ssoid and orderid query parameters are required",
		})
		return
	}

	orderData, err := h.orderService.GetPurchasedOrder(ssoID, orderID)
	if err != nil {
		h.logger.Error("Failed to fetch purchased order", map[string]interface{}{
			"error":   err.Error(),
			"ssoid":   ssoID,
			"orderid": orderID,
		})
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch purchased order",
		})
		return
	}

	if orderData == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Order not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": orderData,
	})
}
