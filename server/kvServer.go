package server

import (
	pb "GoRaftKV/server/kvstore"
	"context"
	"log"
	"sync"
)

type KvServer struct {
	pb.UnimplementedKVStoreServer
	mu    sync.RWMutex
	store map[int32]string
}

func NewKVServer() *KvServer {
	return &KvServer{
		store: make(map[int32]string),
	}
}

func (s *KvServer) Get(ctx context.Context, request *pb.GetRequest) (*pb.GetResponse, error) {
	log.Println("Get request received for key:", request.Key)

	s.mu.RLock()
	defer s.mu.RUnlock()

	value, exists := s.store[request.Key]
	if !exists {
		return &pb.GetResponse{
			Success:      false,
			ErrorMessage: "Key not found",
		}, nil
	}

	return &pb.GetResponse{
		Success: true,
		Value:   value,
	}, nil
}

func (s *KvServer) Set(ctx context.Context, request *pb.SetRequest) (*pb.SetResponse, error) {
	log.Println("Set request received for key:", request.Key)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.store[request.Key] = request.Value
	return &pb.SetResponse{
		Success: true,
	}, nil
}

func (s *KvServer) Delete(ctx context.Context, request *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	log.Println("Delete request received for key:", request.Key)

	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.store[request.Key]
	if !exists {
		return &pb.DeleteResponse{
			Success:      false,
			ErrorMessage: "Key not found",
		}, nil
	}

	delete(s.store, request.Key)
	return &pb.DeleteResponse{
		Success: true,
	}, nil
}
