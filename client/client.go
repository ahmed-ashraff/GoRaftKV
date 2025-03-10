package main

import (
	"GoRaftKV/server/kvstore"
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
)

func main() {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	conn, err := grpc.NewClient("localhost:50051", opts...)
	if err != nil {
		log.Fatal("Could not connect to service")
	}

	defer func(conn *grpc.ClientConn) {
		_ = conn.Close()
	}(conn)

	client := kvstore.NewKVStoreClient(conn)

	// Test Set
	setResponse, err := client.Set(context.Background(), &kvstore.SetRequest{Key: 1, Value: "Hello"})
	if err != nil {
		log.Fatalf("Set failed: %v", err)
	}
	log.Printf("Set Response: %v", setResponse)

	// Test Get
	getResponse, err := client.Get(context.Background(), &kvstore.GetRequest{Key: 1})
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	log.Printf("Get Response: %v", getResponse)

	// Test Delete
	deleteResponse, err := client.Delete(context.Background(), &kvstore.DeleteRequest{Key: 1})
	if err != nil {
		log.Fatalf("Delete failed: %v", err)
	}
	log.Printf("Delete Response: %v", deleteResponse)
}
