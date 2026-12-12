package main

import (
	"log"

	"github.com/zrajesh/go-microservice/services/orders/service"
)

func main() {
	orderService := service.NewOrderService()

	httpServer := NewHttpServer(":8000", orderService)
	go func() {
		if err := httpServer.Run(); err != nil {
			log.Fatalf("http server error: %v", err)
		}
	}()

	grpcServer := NewGRPCServer(":9000", orderService)
	if err := grpcServer.Run(); err != nil {
		log.Fatalf("grpc server error: %v", err)
	}
}
