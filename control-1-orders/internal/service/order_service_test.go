package service_test

import (
	"context"
	"math"
	"testing"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/service"
	"github.com/stretchr/testify/require"
)

type repositoryStub struct {
	value order.Order
}

func (r *repositoryStub) Create(_ context.Context, value order.Order) (order.Order, error) {
	value.ID = 1
	r.value = value
	return value, nil
}

func (r *repositoryStub) GetByID(_ context.Context, id int64) (order.Order, error) {
	if id == 0 || r.value.ID != id {
		return order.Order{}, order.ErrOrderNotFound
	}
	return r.value, nil
}

func (r *repositoryStub) List(_ context.Context) ([]order.Order, error) {
	return []order.Order{r.value}, nil
}

func (r *repositoryStub) Update(ctx context.Context, id int64, change func(order.Order) (order.Order, error)) (order.Order, error) {
	current, err := r.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}
	value, err := change(current)
	if err != nil {
		return order.Order{}, err
	}
	r.value = value
	return value, nil
}

func TestCreateOrder(t *testing.T) {
	ctx := context.Background()
	repo := &repositoryStub{}
	svc := service.NewOrderService(repo)
	input := order.CreateOrderInput{Items: []order.Item{
		{Name: "Keyboard", Quantity: 2, Price: 500},
		{Name: "Mouse", Quantity: 3, Price: 200},
	}}
	value, err := svc.Create(ctx, input)
	require.NoError(t, err)
	require.Equal(t, int64(1), value.ID)
	require.Equal(t, input.Items, value.Items)
	require.Equal(t, int64(1600), value.TotalPrice)
	require.Equal(t, order.StatusNew, value.Status)
	require.False(t, value.CreatedAt.IsZero())
	require.Equal(t, []order.StatusChange{{Status: order.StatusNew, ChangedAt: value.CreatedAt}}, value.History)
	require.Equal(t, value, repo.value)
}

func TestRejectInvalidOrder(t *testing.T) {
	tests := map[string][]order.Item{
		"no items":          nil,
		"empty name":        {{Name: " ", Quantity: 1, Price: 100}},
		"zero quantity":     {{Name: "Mouse", Quantity: 0, Price: 100}},
		"negative quantity": {{Name: "Mouse", Quantity: -1, Price: 100}},
		"zero price":        {{Name: "Mouse", Quantity: 1, Price: 0}},
		"negative price":    {{Name: "Mouse", Quantity: 1, Price: -100}},
		"overflow":          {{Name: "Mouse", Quantity: 2, Price: math.MaxInt64}},
	}
	for name, items := range tests {
		t.Run(name, func(t *testing.T) {
			repo := &repositoryStub{}
			_, err := service.NewOrderService(repo).Create(context.Background(), order.CreateOrderInput{Items: items})
			require.ErrorIs(t, err, order.ErrInvalidOrder)
			require.Zero(t, repo.value.ID)
		})
	}
}

func TestReadOrders(t *testing.T) {
	ctx := context.Background()
	want := order.Order{ID: 1, Status: order.StatusNew}
	svc := service.NewOrderService(&repositoryStub{value: want})
	value, err := svc.GetByID(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, want, value)
	values, err := svc.List(ctx)
	require.NoError(t, err)
	require.Equal(t, []order.Order{want}, values)

	_, err = svc.GetByID(ctx, 2)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
	_, err = svc.History(ctx, 2)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
	_, err = svc.UpdateStatus(ctx, 2, order.StatusCancelled)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
}
