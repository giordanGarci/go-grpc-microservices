package user

import (
	"context"
	"fmt"
	"math/rand"
	"sync"

	"github.com/giordanGarci/grpc-channel-project/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserField int

const (
	UserFieldId UserField = iota
	UserFieldName
)

type UserService struct {
	mu          sync.Mutex
	users       map[string]*User
	notifClient pb.NotificationServiceClient
	pb.UnimplementedUserServiceServer
}

func NewService(notifClient pb.NotificationServiceClient) *UserService {
	return &UserService{
		users:       make(map[string]*User),
		notifClient: notifClient,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	fmt.Println("Creating user with name:", req.Name)
	exists := s.verifyIfParameterAlreadyExists(UserFieldName, req.Name)

	if exists {
		return nil, status.Error(codes.InvalidArgument, "name already exists")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.generateID()
	user := &User{
		ID:   id,
		Name: req.Name,
	}

	s.users[id] = user

	fmt.Println("user created with ID:", id)
	return &pb.CreateUserResponse{UserId: id}, nil

}

func (s *UserService) verifyIfParameterAlreadyExists(field UserField, value interface{}) bool {
	for _, user := range s.users {
		switch field {
		case UserFieldId:
			if user.ID == value.(string) {
				fmt.Println("UserId already exists:", value.(string))
				return true
			}
		case UserFieldName:
			if user.Name == value.(string) {
				fmt.Println("UserName already exists:", value.(string))
				return true
			}
		}
	}
	return false
}

func (s *UserService) generateID() string {
	return fmt.Sprintf("%d", len(s.users)+rand.Intn(1000)+1)
}
