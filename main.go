package main

import (
	"context"
	"errors"
	"grpc-course-protobuf/pb/chat"
	"grpc-course-protobuf/pb/user"
	"io"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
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

type chatService struct {
	// Implementasikan metode layanan chat di sini
	chat.UnimplementedChatServiceServer
}

// Client Streaming = banyak request, satu response
func (cs *chatService) SendMessage(stream grpc.ClientStreamingServer[chat.ChatMessage, chat.ChatResponse]) error {
	// recv utk mengambil message dari client
	for {
		req, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return status.Errorf(codes.Unknown, "Error receiving message %v", err)
		}

		// cek receive message dari client
		log.Printf("Receive message : %s to %d", req.Content, req.UserId)
	}

	// return response dari message cleint
	return stream.SendAndClose(&chat.ChatResponse{
		Message: "Thanks for the message",
	})
}

// Server Streaming = satu request, banyak response
func (cs *chatService) ReceiveMessage(request *chat.ReceiveMessageRequest, stream grpc.ServerStreamingServer[chat.ChatMessage]) error {
	log.Printf("Got connection from %d :", request.UserId)

	err := stream.Send(&chat.ChatMessage{
		UserId:  2001,
		Content: "Hi from server",
	})

	if err != nil {
		return status.Errorf(codes.Unknown, "Error receiving message %v", err)
	}

	err = stream.Send(&chat.ChatMessage{
		UserId:  2001,
		Content: "where are u ?",
	})

	if err != nil {
		return status.Errorf(codes.Unknown, "Error receiving message %v", err)
	}

	return nil
}

// Bidirectional Streaming = banyak request, banyak response
func (cs *chatService) Chat(stream grpc.BidiStreamingServer[chat.ChatMessage, chat.ChatMessage]) error {

	// looping karena bisa banyak request & response
	// tangkap dulu receiv karena bisa saya client mengirimkan duluan
	for {
		_, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return status.Errorf(codes.Unknown, "Error receiving message %v", err)
		}

		// kirim juga balesan atau kirim message
		err = stream.Send(&chat.ChatMessage{
			UserId:  2001,
			Content: "bidirectional-Server : Hallo :) ",
		})

		if err != nil {
			return status.Errorf(codes.Unknown, "Error sending message %v", err)
		}

	}

	return nil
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

	// user.RegisterUserServiceServer digunakan untuk mendaftarkan implementasi layanan UserService ke server gRPC. Dengan mendaftarkan layanan ini, server akan tahu bagaimana menangani permintaan yang masuk untuk layanan UserService.
	user.RegisterUserServiceServer(server, &userService{})

	// register chat service
	chat.RegisterChatServiceServer(server, &chatService{})

	// reflection.Register(server) utk mendaftarkan server gRPC ke reflection service. Reflection service memungkinkan klien untuk menanyakan informasi tentang layanan yang tersedia di server gRPC, termasuk metode dan tipe pesan yang digunakan. Ini sangat berguna untuk pengembangan dan debugging, karena memungkinkan klien untuk mengetahui apa yang dapat mereka panggil pada server tanpa harus memiliki file .proto yang sama.
	reflection.Register(server)

	if err := server.Serve(lis); err != nil {
		log.Fatal("failed to serve", err)
	} else {
		log.Println("Server is running...")
	}

}
