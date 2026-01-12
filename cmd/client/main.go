package main

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/giordanGarci/grpc-channel-project/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	fmt.Println("Starting gRPC client...")
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userClient := pb.NewUserServiceClient(conn)
	fmt.Println("Creating user...")
	createUserResp, err := userClient.CreateUser(ctx, &pb.CreateUserRequest{Name: "Carlos"})
	if err != nil {
		log.Fatalf("could not create user: %v", err)
	}
	userId := createUserResp.UserId
	log.Printf("User created with ID: %s", userId)
	notifClient := pb.NewNotificationServiceClient(conn)

	stream, err := notifClient.StreamNotification(ctx, &pb.SubscribeRequest{ClientId: userId})
	if err != nil {
		log.Fatalf("could not subscribe to notifications: %v", err)
	}

	go func() {
		for {
			msg, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					log.Println("Stream fechado pelo servidor")
					return
				}
				log.Printf("Conexão encerrada: %v", err)
				return
			}
			log.Printf("Received notification: %s", msg.Content)
		}
	}()

	orderClient := pb.NewOrderServiceClient(conn)
	createOrderResp, err := orderClient.CreateOrder(ctx, &pb.CreateOrderRequest{
		UserId:  userId,
		ItemIds: []string{"item1", "item2"},
	})
	if err != nil {
		log.Fatalf("could not create order: %v", err)
	}
	log.Printf("Order created with ID: %s", createOrderResp.OrderId)
	log.Println("Client running, press Ctrl+C to exit...")
	select {}
}
