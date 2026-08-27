package main

import (
	"context"
	"grpc-course-protobuf/pb/user"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	clientConn, err := grpc.NewClient("localhost:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("failed to connect to server", err)
	}

	userClient := user.NewUserServiceClient(clientConn)

	resp, err := userClient.CreateUser(context.Background(), &user.User{
		Id:       1,
		FullName: "testing",
		Age:      25,
		Balance:  8000000,
		Address: &user.Address{
			FullAddress: "jln.Testing",
			Province:    "Prov Testing",
			City:        "Kota Testing",
		},
	})

	if err != nil {
		log.Fatal("failed to create user", err)
	}

	log.Println("Got message from server : ", resp.Message)

}
