package service

import (
	"context"

	"github.com/yadukrishnan2004/auth-service/internal/auth"
	"github.com/yadukrishnan2004/auth-service/internal/config"
	"github.com/yadukrishnan2004/auth-service/internal/repository"
	pb "github.com/yadukrishnan2004/backend/proto/auth"

	"github.com/google/uuid"
	userpb "github.com/yadukrishnan2004/backend/proto/user"
)

type AuthService struct {
	pb.UnimplementedAuthServiceServer
	repo *repository.AuthRepository
	cfg *config.Config
	userClient userpb.UserServiceClient
}

func NewAuthService(
	repo *repository.AuthRepository,
	cfg *config.Config,
	userClient userpb.UserServiceClient,
) *AuthService {

	return &AuthService{
		repo:       repo,
		cfg:        cfg,
		userClient: userClient,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.AuthResponse, error) {

	hashedPassword, _ := auth.HashPassword(req.Password)

	user := &repository.User{
		ID:       uuid.NewString(),
		Email:    req.Email,
		Password: hashedPassword,
	}

_, err := s.userClient.CreateProfile(
	context.Background(),
	&userpb.CreateProfileRequest{
		Id:    user.ID,
		Name:  req.Name,
		Email: req.Email,
	},
)

if err != nil {
	return nil, err
}
	token, err := auth.GenerateToken(
	user.ID,
	s.cfg.JWTSecret,
)
if err!=nil{
	return nil,err
}
	return &pb.AuthResponse{
		Token: token,
	}, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	req *pb.LoginRequest,
) (*pb.AuthResponse, error) {

	user, _ := s.repo.GetUserByEmail(req.Email)

	_ = auth.CheckPassword(user.Password, req.Password)

	token, err := auth.GenerateToken(
	user.ID,
	s.cfg.JWTSecret,
)
if err!=nil{
	return nil,err
}
	return &pb.AuthResponse{
		Token: token,
	}, nil
}