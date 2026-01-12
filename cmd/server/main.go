package main

import (
	"log"
	"net"

	"github.com/giordanGarci/grpc-channel-project/internal/notification"
	"github.com/giordanGarci/grpc-channel-project/internal/order"
	"github.com/giordanGarci/grpc-channel-project/internal/user"
	"github.com/giordanGarci/grpc-channel-project/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	notifSvc := notification.NewService()
	pb.RegisterNotificationServiceServer(grpcServer, notifSvc)

	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Falha ao criar cliente interno: %v", err)
	}
	defer conn.Close()
	notifClient := pb.NewNotificationServiceClient(conn)

	orderSvc := order.NewService(notifClient)
	pb.RegisterOrderServiceServer(grpcServer, orderSvc)

	userSvc := user.NewService(notifClient)
	pb.RegisterUserServiceServer(grpcServer, userSvc)

	log.Println("Servidor gRPC rodando na porta :50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Erro ao subir servidor: %v", err)
	}
}
