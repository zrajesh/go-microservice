package service

import (
	"context"
	"sync"

	"github.com/zrajesh/go-microservice/services/common/genproto/orders"
)

type OrderService struct {
	mu     sync.RWMutex
	nextID int32
	orders []*orders.Order
}

func NewOrderService() *OrderService {
	return &OrderService{nextID: 1}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *orders.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	order.OrderID = s.nextID
	s.nextID++
	s.orders = append(s.orders, order)

	return nil
}

func (s *OrderService) GetOrders(ctx context.Context, customerID int32) []*orders.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	res := make([]*orders.Order, 0)
	for _, o := range s.orders {
		if o.GetCustomerID() == customerID {
			res = append(res, o)
		}
	}

	return res
}
