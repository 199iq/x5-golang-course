package service

import (
	"time"

	"example.com/order-service/internal/order"
)

func knownStatus(status order.Status) bool {
	switch status {
	case order.StatusNew, order.StatusProcessing, order.StatusCompleted, order.StatusCancelled:
		return true
	default:
		return false
	}
}

func allowedTransition(from, to order.Status) bool {
	return from == order.StatusNew && (to == order.StatusProcessing || to == order.StatusCancelled) ||
		from == order.StatusProcessing && (to == order.StatusCompleted || to == order.StatusCancelled)
}

func appendChange(history []order.StatusChange, status order.Status) []order.StatusChange {
	now := time.Now().UTC()
	if n := len(history); n > 0 && now.Before(history[n-1].ChangedAt) {
		now = history[n-1].ChangedAt
	}
	return append(history, order.StatusChange{Status: status, ChangedAt: now})
}
