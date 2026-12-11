package service

import (
	"fmt"
	"math"
	"strings"

	"example.com/order-service/internal/order"
)

func totalPrice(items []order.Item) (int64, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("%w: at least one item is required", order.ErrInvalidOrder)
	}
	var total int64
	for i, item := range items {
		if strings.TrimSpace(item.Name) == "" || item.Quantity <= 0 || item.Price <= 0 {
			return 0, fmt.Errorf("%w: item %d requires a name and positive quantity and price", order.ErrInvalidOrder, i+1)
		}
		if item.Price > (math.MaxInt64-total)/int64(item.Quantity) {
			return 0, fmt.Errorf("%w: total price exceeds the supported range", order.ErrInvalidOrder)
		}
		total += item.Price * int64(item.Quantity)
	}
	return total, nil
}
