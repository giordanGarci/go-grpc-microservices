package notification

import (
	"context"
	"sync"

	"github.com/giordanGarci/grpc-channel-project/pb"
)

type NotificationService struct {
	pb.UnimplementedNotificationServiceServer
	mu      sync.Mutex
	clients map[string]chan string
}

func NewService() *NotificationService {
	return &NotificationService{
		clients: make(map[string]chan string),
	}
}
func (s *NotificationService) StreamNotification(req *pb.SubscribeRequest, stream pb.NotificationService_StreamNotificationServer) error {
	s.mu.Lock()
	clientChan := make(chan string)
	s.clients[req.ClientId] = clientChan
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.clients, req.ClientId)
		s.mu.Unlock()
		close(clientChan)
	}()

	for {
		select {
		case msg := <-clientChan:
			if err := stream.Send(&pb.NotificationMessage{Content: msg}); err != nil {
				return err
			}
		case <-stream.Context().Done():
			return nil
		}
	}
}

func (s *NotificationService) PublishNotification(ctx context.Context, req *pb.PublishRequest) (*pb.PublishResponse, error) {
	s.mu.Lock()
	ch, ok := s.clients[req.ClientId]
	s.mu.Unlock()
	if ok {
		ch <- req.Content
	}
	return &pb.PublishResponse{Success: true}, nil
}
