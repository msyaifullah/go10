package services

import (
	"context"
	"fmt"

	"loan-service/pkg/database"
	"loan-service/pkg/logger"
)

type OrderService struct {
	firestore *database.FirestoreAdapter
	logger    *logger.Logger
}

func NewOrderService(firestore *database.FirestoreAdapter, logger *logger.Logger) OrderServiceInterface {
	return &OrderService{
		firestore: firestore,
		logger:    logger,
	}
}

func (s *OrderService) GetPurchasedOrder(ssoID, orderID string) (map[string]interface{}, error) {
	path := fmt.Sprintf("customer-orders/%s/orders/%s", ssoID, orderID)
	doc, err := s.firestore.GetDocument(context.Background(), path)
	if err != nil {
		s.logger.Error("Failed to fetch order from Firestore", map[string]interface{}{
			"error": err.Error(),
			"path":  path,
		})
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	if !doc.Exists() {
		return nil, nil // Or return a specific error depending on your design
	}

	return doc.Data(), nil
}
