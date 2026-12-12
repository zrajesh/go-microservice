package main

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewGRPCClient(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
}

func main() {
	conn, err := NewGRPCClient("localhost:9000")
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	httpServer := NewHttpServer(":1000", conn)
	if err := httpServer.Run(); err != nil {
		log.Fatalf("http server error: %v", err)
	}
}
