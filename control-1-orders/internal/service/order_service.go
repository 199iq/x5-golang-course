package service

import (
	"context"
	"time"

	"example.com/order-service/internal/order"
)

type OrderService struct {
	repository order.Repository
}

func NewOrderService(repository order.Repository) *OrderService {
	return &OrderService{repository: repository}
}

func (s *OrderService) Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error) {
	total, err := totalPrice(input.Items)
	if err != nil {
		return order.Order{}, err
	}
	now := time.Now().UTC()
	return s.repository.Create(ctx, order.Order{
		Items:      input.Items,
		TotalPrice: total,
		Status:     order.StatusNew,
		CreatedAt:  now,
		History:    []order.StatusChange{{Status: order.StatusNew, ChangedAt: now}},
	})
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (order.Order, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *OrderService) List(ctx context.Context) ([]order.Order, error) {
	return s.repository.List(ctx)
}

func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	if !knownStatus(status) {
		return order.Order{}, order.ErrInvalidStatus
	}
	return s.repository.Update(ctx, id, func(value order.Order) (order.Order, error) {
		if !allowedTransition(value.Status, status) {
			return order.Order{}, order.ErrInvalidStatusTransition
		}
		value.Status = status
		value.History = appendChange(value.History, status)
		return value, nil
	})
}

func (s *OrderService) History(ctx context.Context, id int64) ([]order.StatusChange, error) {
	value, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return value.History, nil
}
