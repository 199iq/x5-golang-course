package service_test

import (
	"context"
	"errors"
	"testing"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"
	"github.com/stretchr/testify/require"
)

func TestStatusTransitions(t *testing.T) {
	tests := []struct {
		from, to order.Status
		wantErr  error
	}{
		{order.StatusNew, order.StatusProcessing, nil},
		{order.StatusNew, order.StatusCancelled, nil},
		{order.StatusProcessing, order.StatusCompleted, nil},
		{order.StatusProcessing, order.StatusCancelled, nil},
		{order.StatusNew, order.StatusCompleted, order.ErrInvalidStatusTransition},
		{order.StatusNew, order.StatusNew, order.ErrInvalidStatusTransition},
		{order.StatusCompleted, order.StatusCancelled, order.ErrInvalidStatusTransition},
		{order.StatusCancelled, order.StatusProcessing, order.ErrInvalidStatusTransition},
		{order.StatusNew, "shipped", order.ErrInvalidStatus},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+"_to_"+string(tt.to), func(t *testing.T) {
			repo := &repositoryStub{value: order.Order{ID: 1, Status: tt.from}}
			svc := service.NewOrderService(repo)
			value, err := svc.UpdateStatus(context.Background(), 1, tt.to)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Equal(t, tt.from, repo.value.Status)
				require.Empty(t, repo.value.History)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.to, value.Status)
			require.Equal(t, value, repo.value)
		})
	}
}

func TestStatusHistory(t *testing.T) {
	ctx := context.Background()
	svc := service.NewOrderService(&repositoryStub{})
	value, err := svc.Create(ctx, order.CreateOrderInput{
		Items: []order.Item{{Name: "Mouse", Quantity: 1, Price: 100}},
	})
	require.NoError(t, err)
	for _, status := range []order.Status{order.StatusProcessing, order.StatusCompleted} {
		_, err := svc.UpdateStatus(ctx, value.ID, status)
		require.NoError(t, err)
	}
	history, err := svc.History(ctx, value.ID)
	require.NoError(t, err)
	require.Len(t, history, 3)
	for i, status := range []order.Status{order.StatusNew, order.StatusProcessing, order.StatusCompleted} {
		require.Equal(t, status, history[i].Status)
		if i > 0 {
			require.False(t, history[i].ChangedAt.Before(history[i-1].ChangedAt))
		}
	}
}

func TestConcurrentStatusUpdatesAcrossServices(t *testing.T) {
	ctx := context.Background()
	repo := memory.NewOrderRepository()
	first, second := service.NewOrderService(repo), service.NewOrderService(repo)
	value, err := first.Create(ctx, order.CreateOrderInput{
		Items: []order.Item{{Name: "Mouse", Quantity: 1, Price: 100}},
	})
	require.NoError(t, err)

	start := make(chan struct{})
	results := make(chan error, 2)
	for _, svc := range []*service.OrderService{first, second} {
		go func() {
			<-start
			_, err := svc.UpdateStatus(ctx, value.ID, order.StatusProcessing)
			results <- err
		}()
	}
	close(start)
	succeeded, conflicted := 0, 0
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, order.ErrInvalidStatusTransition):
			conflicted++
		default:
			t.Fatalf("unexpected update error: %v", err)
		}
	}
	require.Equal(t, 1, succeeded)
	require.Equal(t, 1, conflicted)
	history, err := first.History(ctx, value.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, order.StatusProcessing, history[1].Status)
}
