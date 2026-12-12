package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/zrajesh/go-microservice/services/common/genproto/orders"
	"google.golang.org/grpc"
)

const defaultCustomerID = 42

var ordersTemplate = template.Must(template.New("orders").Parse(ordersHTML))

type httpServer struct {
	addr string
	conn *grpc.ClientConn
}

func NewHttpServer(addr string, conn *grpc.ClientConn) *httpServer {
	return &httpServer{addr: addr, conn: conn}
}

func (s *httpServer) Run() error {
	router := http.NewServeMux()
	c := orders.NewOrderServiceClient(s.conn)

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		customerID := int32(defaultCustomerID)
		if v := r.URL.Query().Get("customerID"); v != "" {
			id, err := strconv.ParseInt(v, 10, 32)
			if err != nil || id <= 0 {
				http.Error(w, "invalid customerID", http.StatusBadRequest)
				return
			}
			customerID = int32(id)
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		_, err := c.CreateOrder(ctx, &orders.CreateOrderRequest{
			CustomerID: customerID,
			ProductID:  3123,
			Quantity:   2,
		})
		if err != nil {
			log.Printf("create order: %v", err)
			http.Error(w, "failed to create order", http.StatusBadGateway)
			return
		}

		res, err := c.GetOrders(ctx, &orders.GetOrdersRequest{
			CustomerID: customerID,
		})
		if err != nil {
			log.Printf("get orders: %v", err)
			http.Error(w, "failed to get orders", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := ordersTemplate.Execute(w, res.GetOrders()); err != nil {
			log.Printf("template error: %v", err)
		}
	})

	server := &http.Server{
		Addr:              s.addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	log.Println("Starting HTTP server on", s.addr)
	return server.ListenAndServe()
}

const ordersHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>Kitchen Orders</title>
</head>
<body>
    <h1>Orders List</h1>
    <table border="1">
        <tr>
            <th>Order ID</th>
            <th>Customer ID</th>
            <th>Product ID</th>
            <th>Quantity</th>
        </tr>
        {{range .}}
        <tr>
            <td>{{.OrderID}}</td>
            <td>{{.CustomerID}}</td>
            <td>{{.ProductID}}</td>
            <td>{{.Quantity}}</td>
        </tr>
        {{end}}
    </table>
</body>
</html>`
