package server

import (
	pb "GoRaftKV/server/kvstore"
	"context"
	"log"
)

type KvServer struct {
	pb.UnimplementedKVStoreServer
}

func NewKVServer() *KvServer {
	return &KvServer{}
}

func (s *KvServer) Get(ctx context.Context, request *pb.GetRequest) (*pb.GetResponse, error) {
	log.Println("Get listening..")
	return &pb.GetResponse{}, nil
}

func (s *KvServer) Set(ctx context.Context, request *pb.SetRequest) (*pb.SetResponse, error) {
	log.Println("Set listening..")
	return &pb.SetResponse{}, nil
}

func (s *KvServer) Delete(ctx context.Context, request *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	log.Println("Delete listening..")
	return &pb.DeleteResponse{}, nil
}
