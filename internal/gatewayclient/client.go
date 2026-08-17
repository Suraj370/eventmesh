// Package gatewayclient is a thin wrapper any producer service in the mesh
// uses to publish events through the gateway, so every producer talks to
// the same gRPC contract instead of writing to Kafka directly.
package gatewayclient

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cotishq/eventmesh/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	rpc  proto.GatewayServiceClient
	source string
}

func Dial(addr, source string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial gateway: %w", err)
	}
	return &Client{conn: conn, rpc: proto.NewGatewayServiceClient(conn), source: source}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

// Publish marshals payload to JSON and sends it through the gateway.
func (c *Client) Publish(ctx context.Context, id, eventType string, payload any) (topic string, err error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}

	resp, err := c.rpc.PublishEvent(ctx, &proto.PublishEventRequest{
		Id:      id,
		Type:    eventType,
		Source:  c.source,
		Payload: string(body),
	})
	if err != nil {
		return "", err
	}
	return resp.GetTopic(), nil
}
