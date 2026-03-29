package grpcclient

import (
	"log"

	authv1 "xyliving-be/shared/proto/auth/v1"

	"google.golang.org/grpc"
)

type Clients struct {
	Auth authv1.AuthServiceClient
	conn *grpc.ClientConn
}

func NewClients() *Clients {
	conn, err := grpc.Dial("auth-service:9093", grpc.WithInsecure())
	if err != nil {
		log.Fatal("failed to connect to auth service:", err)
	}

	authClient := authv1.NewAuthServiceClient(conn)

	return &Clients{
		Auth: authClient,
		conn: conn,
	}
}

func (c *Clients) Close() error {
	return c.conn.Close()
}
