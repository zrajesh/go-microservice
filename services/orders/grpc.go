package main

import (
	"log"
	"net"

	handler "github.com/zrajesh/go-microservice/services/orders/handler/orders"
	"github.com/zrajesh/go-microservice/services/orders/types"
	"google.golang.org/grpc"
)

type gRPCServer struct {
	addr         string
	orderService types.OrderService
}

func NewGRPCServer(addr string, orderService types.OrderService) *gRPCServer {
	return &gRPCServer{addr: addr, orderService: orderService}
}

func (s *gRPCServer) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()

	// register our grpc services
	handler.NewGrpcOrdersService(grpcServer, s.orderService)

	log.Println("Starting gRPC server on", s.addr)

	return grpcServer.Serve(lis)
}
