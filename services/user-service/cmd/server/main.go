package main

import (
	"log"
	"net"

	pb "github.com/yadukrishnan2004/backend/proto/user"

	"github.com/yadukrishnan2004/user-service/internal/config"
	"github.com/yadukrishnan2004/user-service/internal/db"
	"github.com/yadukrishnan2004/user-service/internal/repository"
	"github.com/yadukrishnan2004/user-service/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {

	cfg := config.LoadConfig()

	listener, err := net.Listen(
		"tcp",
		":"+cfg.Port,
	)

	if err != nil {
		log.Fatal(err)
	}

	database := db.NewPostgres(cfg)

	repo := &repository.UserRepository{
		DB: database,
	}

	userService := service.NewUserService(repo)

	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(
		grpcServer,
		userService,
	)

	reflection.Register(grpcServer)

	log.Println("User Service running on :", cfg.Port)

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}