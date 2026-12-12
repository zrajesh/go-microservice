package main

import (
	"log"
	"net/http"
	"time"

	handler "github.com/zrajesh/go-microservice/services/orders/handler/orders"
	"github.com/zrajesh/go-microservice/services/orders/types"
)

type httpServer struct {
	addr         string
	orderService types.OrderService
}

func NewHttpServer(addr string, orderService types.OrderService) *httpServer {
	return &httpServer{addr: addr, orderService: orderService}
}

func (s *httpServer) Run() error {
	router := http.NewServeMux()

	orderHandler := handler.NewHttpOrdersHandler(s.orderService)
	orderHandler.RegisterRouter(router)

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
