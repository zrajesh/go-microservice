package handler

import (
	"context"

	"github.com/zrajesh/go-microservice/services/common/genproto/orders"
	"github.com/zrajesh/go-microservice/services/orders/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrdersGrpcHandler struct {
	ordersService types.OrderService
	orders.UnimplementedOrderServiceServer
}

func NewGrpcOrdersService(grpc *grpc.Server, ordersService types.OrderService) {
	gRPCHandler := &OrdersGrpcHandler{
		ordersService: ordersService,
	}

	orders.RegisterOrderServiceServer(grpc, gRPCHandler)
}

func (h *OrdersGrpcHandler) GetOrders(ctx context.Context, req *orders.GetOrdersRequest) (*orders.GetOrderResponse, error) {
	if req.GetCustomerID() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "customerID must be greater than 0")
	}

	o := h.ordersService.GetOrders(ctx, req.GetCustomerID())
	res := &orders.GetOrderResponse{
		Orders: o,
	}

	return res, nil
}

func (h *OrdersGrpcHandler) CreateOrder(ctx context.Context, req *orders.CreateOrderRequest) (*orders.CreateOrderResponse, error) {
	if err := validateCreateOrder(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	order := &orders.Order{
		CustomerID: req.GetCustomerID(),
		ProductID:  req.GetProductID(),
		Quantity:   req.GetQuantity(),
	}

	if err := h.ordersService.CreateOrder(ctx, order); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	res := &orders.CreateOrderResponse{
		Status: "success",
	}

	return res, nil
}
