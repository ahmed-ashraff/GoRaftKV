package main

import (
	"GoRaftKV/server"
	pb "GoRaftKV/server/kvstore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
)

func main() {
	lis, err := net.Listen("tcp", "localhost:50051")
	if err != nil {
		log.Fatal("Could not listen on port")
	}

	grpcServer := grpc.NewServer()
	reflection.Register(grpcServer)
	pb.RegisterKVStoreServer(grpcServer, server.NewKVServer())
	log.Println("Starting server...")
	_ = grpcServer.Serve(lis)
}
