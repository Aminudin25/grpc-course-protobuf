package main

import (
	"context"
	"grpc-course-protobuf/pb/chat"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Membuat koneksi ke server gRPC
	// grpc.Dial digunakan untuk membuat koneksi ke server gRPC pada alamat tertentu. Dalam hal ini, kita menghubungkan ke server yang berjalan di localhost pada port 8081.
	// insecure.NewCredentials() digunakan untuk membuat kredensial transport yang tidak aman. Ini berarti koneksi tidak akan dienkripsi, yang biasanya digunakan untuk pengembangan lokal.
	// Jika Anda ingin menggunakan koneksi yang aman, Anda dapat menggunakan kredensial TLS/SSL yang sesuai.
	clientConn, err := grpc.NewClient("localhost:8091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("failed to connect to server", err)
	}
	chatClient := chat.NewChatServiceClient(clientConn)

	// ====================================== //
	// contoh implementasi Bidirectional Streaming = banyak request, banyak response
	stream, err := chatClient.Chat(context.Background())
	if err != nil {
		log.Fatal("failed send message to server", err)
	}

	err = stream.Send(&chat.ChatMessage{
		UserId:  1001,
		Content: "bidirectiona-client : hallo from client",
	})

	if err != nil {
		log.Fatal("failed send message-1 to server", err)
	}

	msg, err := stream.Recv()
	if err != nil {
		log.Fatal("failed receive message from server", err)
	}
	log.Printf("Got reply from server %d content %s :", msg.GetUserId(), msg.Content)

	err = stream.Send(&chat.ChatMessage{
		UserId:  1001,
		Content: "bidirectiona-client : i'm here",
	})

	if err != nil {
		log.Fatal("failed send message-2 to server", err)
	}

	msg, err = stream.Recv()
	if err != nil {
		log.Fatal("failed receive message from server", err)
	}
	log.Printf("Got reply from server %d content %s :", msg.GetUserId(), msg.Content)

	// // contoh implementasi Server Streaming = satu request , banyak response
	// chatClient := chat.NewChatServiceClient(clientConn)
	// // karena ini akan menerima message dari server, maka gunakan ReceiveMessage
	// stream, err := chatClient.ReceiveMessage(context.Background(), &chat.ReceiveMessageRequest{
	// 	UserId: 1001,
	// })
	// if err != nil {
	// 	log.Fatal("failed to send message :", err)
	// }

	// for {
	// 	msg, err := stream.Recv()
	// 	if err != nil {
	// 		if errors.Is(err, io.EOF) {
	// 			break
	// 		}

	// 		log.Fatal("failed to recv message :", err)
	// 	}
	// 	fmt.Printf("receiv message from %d content %s\n", msg.UserId, msg.Content)
	// }
	// ================================================== //

	// ================================================= //
	// // ini contoh penggunaan Client Streaming
	// // implement client gRpc untuk layanan ChatService
	// chatClient := chat.NewChatServiceClient(clientConn)
	// stream, err := chatClient.SendMessage(context.Background())
	// if err != nil {
	// 	log.Fatal("Failed to send message", err)
	// }

	// err = stream.Send(&chat.ChatMessage{
	// 	UserId:  173040,
	// 	Content: "Hallo from client",
	// })

	// if err != nil {
	// 	log.Fatal("failed to send via stream 1", err)
	// }

	// err = stream.Send(&chat.ChatMessage{
	// 	UserId:  183040,
	// 	Content: "hallo from client 2",
	// })

	// if err != nil {
	// 	log.Fatal("failed to send via stream 1", err)
	// }

	// res, err := stream.CloseAndRecv()
	// if err != nil {
	// 	log.Fatal("failed for close and recv")
	// }

	// log.Println("connection is closed. Message :", res.Message)
	// =========================================================== //

	// // Membuat klien gRPC untuk layanan UserService
	// userClient := user.NewUserServiceClient(clientConn)

	// // Memanggil metode CreateUser pada layanan UserService
	// resp, err := userClient.CreateUser(context.Background(), &user.User{
	// 	Id:       1,
	// 	FullName: "testing",
	// 	Age:      25,
	// 	Balance:  8000000,
	// 	Address: &user.Address{
	// 		FullAddress: "jln.Testing",
	// 		Province:    "Prov Testing",
	// 		City:        "Kota Testing",
	// 	},
	// })

	// if err != nil {
	// 	log.Fatal("failed to create user", err)
	// }

	// log.Println("Got message from server : ", resp.Message)

}
