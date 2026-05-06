package clients

import (
	pb "github.com/yadukrishnan2004/backend/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewUserClient() pb.UserServiceClient {

	conn, err := grpc.Dial(
		"localhost:50052",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)

	if err != nil {
		panic(err)
	}

	return pb.NewUserServiceClient(conn)
}