package order

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/giordanGarci/grpc-channel-project/pb"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	notifClient pb.NotificationServiceClient
}

func NewService(notifClient pb.NotificationServiceClient) *OrderService {
	return &OrderService{
		notifClient: notifClient,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	fmt.Println("Creating order by user", req.UserId, "for:", req.ItemIds)
	orderId := fmt.Sprint(rand.Intn(1000))

	_, err := s.notifClient.PublishNotification(ctx, &pb.PublishRequest{
		ClientId: req.UserId,
		Content:  fmt.Sprintf("Your order has been created successfully! orderId: %s and items: %v", orderId, req.ItemIds),
	})
	if err != nil {
		return nil, err
	}

	return &pb.CreateOrderResponse{OrderId: orderId}, nil

}
