package client

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
)

type Client struct {
	conn   *grpc.ClientConn
	config *config
}

type Config struct {
	Endpoint string        `jons:"endpoint"`
	Timeout  time.Duration `json:"timeout"`
}

type Option func(*Config)

func WithEndpoint(endpoint string) Option {
	return func(c *Config) {
		e.Endpoint = endpoint
	}
}

func NewClient(ops ...Option) (*Client, error) {
	config := &Config{
		Endpoint: "localhost:50051",
		Timeout:  30 * time.Second,
	}

	for _, opt := range opts {
		opt(config)
	}

	conn, err := grpc.Dial(config.Endpoint, grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("连接失败: %w", err)
	}

	return &Client{
		conn:   conn,
		config: config,
	}, nil
}

func MustClient(opts ...Option) *Client {
	client, err := NewClient(opts...)
	if err != nil {
		panic(fmt.Sprintf("创建客户端失败：%v", err))
	}
	return client
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) HealthCheck(ctx context.Context) (bool, error) {
	return true, nil
}
