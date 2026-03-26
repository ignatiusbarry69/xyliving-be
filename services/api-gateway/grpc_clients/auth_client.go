package grpc_clients

import (
	"os"
	pb "xyliving-be/shared/proto/auth"

	"google.golang.org/grpc"
)

type authServiceClient struct {
	Client pb.AuthServiceClient
	conn *grpc.ClientConn
}

func NewAuthServiceClient() (*authServiceClient, error) {
	authServiceURL :=  os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "auth-service:9091"	
	}
	conn, err := grpc.NewClient(authServiceURL)
	if err != nil {
		return nil,err
	}
	client := pb.NewAuthServiceClient(conn)
	return &authServiceClient{
		Client: client,
		conn: conn,
	},nil
}

func (c *authServiceClient) Close() {
	if c.conn != nil {
		if err:= c.conn.Close(); err!=nil {
			return
		}
	}
}
