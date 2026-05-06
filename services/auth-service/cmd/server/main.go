package main

import (
	"log"
	"net"
	"github.com/yadukrishnan2004/auth-service/internal/clients"
	"github.com/yadukrishnan2004/auth-service/internal/config"
	"github.com/yadukrishnan2004/auth-service/internal/db"
	"github.com/yadukrishnan2004/auth-service/internal/repository"
	service "github.com/yadukrishnan2004/auth-service/internal/serivce"
	pb "github.com/yadukrishnan2004/backend/proto/auth"

	"google.golang.org/grpc"

	"google.golang.org/grpc/reflection"
)

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	cfg := config.LoadConfig()
	database := db.NewPostgres(cfg)
	userClient := clients.NewUserClient()

	repo := &repository.AuthRepository{
		DB: database,
	}

	authService := service.NewAuthService(
		repo,
		cfg,
		userClient,
	)
	grpcServer := grpc.NewServer()

	pb.RegisterAuthServiceServer(
		grpcServer,
		authService,
	)

	reflection.Register(grpcServer)

	log.Println("Auth Service running on :50051")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
