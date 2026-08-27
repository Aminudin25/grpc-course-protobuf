package main

import (
	"context"
	"grpc-course-protobuf/pb/user"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type userService struct {
	// Implementasikan metode layanan di sini
	user.UnimplementedUserServiceServer
}

func (us *userService) CreateUser(ctx context.Context, userRequest *user.User) (*user.CreateResponse, error) {
	log.Println("user is created")
	return &user.CreateResponse{
		Message: "User created successfully",
	}, nil
}

func main() {
	// net.listen itu digunakan untuk membuat listener TCP pada alamat tertentu. Dalam hal ini, kita membuat listener pada port 8091.
	lis, err := net.Listen("tcp", ":8091")
	if err != nil {
		log.Fatal("failed to listen", err)
	} else {
		log.Println("Server is listening on port 8091")
	}

	// grpc.NewServer() digunakan untuk membuat instance server gRPC baru. Server ini akan menangani permintaan gRPC yang masuk.
	server := grpc.NewServer()

	user.RegisterUserServiceServer(server, &userService{})

	reflection.Register(server)

	if err := server.Serve(lis); err != nil {
		log.Fatal("failed to serve", err)
	} else {
		log.Println("Server is running...")
	}

}
