package handler

import (
	"fmt"

	"github.com/zrajesh/go-microservice/services/common/genproto/orders"
)

func validateCreateOrder(req *orders.CreateOrderRequest) error {
	if req.GetCustomerID() <= 0 {
		return fmt.Errorf("customerID must be greater than 0")
	}
	if req.GetProductID() <= 0 {
		return fmt.Errorf("productID must be greater than 0")
	}
	if req.GetQuantity() <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	return nil
}
