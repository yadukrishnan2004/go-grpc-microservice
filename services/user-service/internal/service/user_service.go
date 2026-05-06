package service

import (
	"context"

	commonpb "github.com/yadukrishnan2004/backend/proto/common"
	pb "github.com/yadukrishnan2004/backend/proto/user"

	"github.com/yadukrishnan2004/user-service/internal/repository"
)

type UserService struct {
	pb.UnimplementedUserServiceServer
	repo *repository.UserRepository
}

func NewUserService(
	repo *repository.UserRepository,
) *UserService {

	return &UserService{
		repo: repo,
	}
}

func (s *UserService) GetProfile(
	ctx context.Context,
	req *commonpb.IDRequest,
) (*pb.UserResponse, error) {

	user, err := s.repo.GetProfile(req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{
			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
	}, nil
}

func (s *UserService) UpdateProfile(
	ctx context.Context,
	req *pb.UpdateUserRequest,
) (*pb.UserResponse, error) {

	err := s.repo.UpdateProfile(
		req.Id,
		req.Name,
	)

	if err != nil {
		return nil, err
	}

	user, err := s.repo.GetProfile(req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{
			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
	}, nil
}

func (s *UserService) DeleteProfile(
	ctx context.Context,
	req *commonpb.IDRequest,
) (*commonpb.Response, error) {

	err := s.repo.DeleteProfile(req.Id)
	if err != nil {
		return nil, err
	}

	return &commonpb.Response{
		Message: "profile deleted",
	}, nil
}

func (s *UserService) CreateProfile(
	ctx context.Context,
	req *pb.CreateProfileRequest,
) (*pb.UserResponse, error) {

	user := &repository.User{
		ID:    req.Id,
		Name:  req.Name,
		Email: req.Email,
	}

	err := s.repo.CreateProfile(user)
	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{

			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
	}, nil
}