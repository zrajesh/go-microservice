package types

import (
	"context"

	"github.com/zrajesh/go-microservice/services/common/genproto/orders"
)

type OrderService interface {
	CreateOrder(context.Context, *orders.Order) error
	GetOrders(context.Context, int32) []*orders.Order
}
