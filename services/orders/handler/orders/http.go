package handler

import (
	"net/http"

	"github.com/zrajesh/go-microservice/services/common/genproto/orders"
	"github.com/zrajesh/go-microservice/services/common/util"
	"github.com/zrajesh/go-microservice/services/orders/types"
)

type OrdersHttpHandler struct {
	ordersService types.OrderService
}

func NewHttpOrdersHandler(orderService types.OrderService) *OrdersHttpHandler {
	handler := &OrdersHttpHandler{
		ordersService: orderService,
	}

	return handler
}

func (h *OrdersHttpHandler) RegisterRouter(router *http.ServeMux) {
	router.HandleFunc("POST /orders", h.CreateOrder)
}

func (h *OrdersHttpHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req orders.CreateOrderRequest
	if err := util.ParseJSON(r, &req); err != nil {
		util.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := validateCreateOrder(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, err)
		return
	}

	order := &orders.Order{
		CustomerID: req.GetCustomerID(),
		ProductID:  req.GetProductID(),
		Quantity:   req.GetQuantity(),
	}

	if err := h.ordersService.CreateOrder(r.Context(), order); err != nil {
		util.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	res := &orders.CreateOrderResponse{Status: "success"}
	util.WriteJSON(w, http.StatusOK, res)
}
