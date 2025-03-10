protos:
	protoc --go_out=. --go-grpc_out=. kvstore.proto

run:
	go run .\main.go