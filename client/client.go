// Package client is a small Go client for the goyoutube audio plugin.
package client

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/brutalzinn/goyoutube/gen/goyoutube/v1"
)

type (
	Request  = pb.FetchRequest
	Response = pb.FetchResponse
	Health   = pb.HealthResponse
)

type Client struct {
	conn *grpc.ClientConn
	api  pb.AudioSourceClient
}

// Dial connects to a goyoutube server, e.g. "127.0.0.1:50052".
func Dial(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, api: pb.NewAudioSourceClient(conn)}, nil
}

func (c *Client) Fetch(ctx context.Context, r *Request) (*Response, error) {
	return c.api.Fetch(ctx, r)
}

func (c *Client) Health(ctx context.Context) (*Health, error) {
	return c.api.Health(ctx, &pb.HealthRequest{})
}

func (c *Client) Close() error { return c.conn.Close() }
