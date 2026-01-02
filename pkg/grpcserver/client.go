package grpc

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"

	"os"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	cfg  *config.Config
	c    *grpc.ClientConn
	opts []grpc.DialOption
}

func NewClient(cfg *config.Config, opts ...grpc.DialOption) *Client {
	client := &Client{
		cfg:  cfg,
		opts: opts,
	}

	if client.cfg.GrpcClient.UseSSL {
		client.opts = append(client.opts, grpc.WithTransportCredentials(client.credentials()))
	} else {
		client.opts = append(client.opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	return client
}

func (c *Client) Dial(target string) *grpc.ClientConn {
	client, err := grpc.NewClient(target, c.opts...)
	if err != nil {
		return nil
	}

	return client
}

func (c *Client) credentials() credentials.TransportCredentials {
	pemClientCA, err := os.ReadFile(c.cfg.GrpcClient.SSLCert)
	if err != nil {
		return nil
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemClientCA) {
		fmt.Println("failed to append client certs")
		return nil
	}

	// Create the credentials and return it
	cfg := &tls.Config{
		RootCAs: certPool,
	}

	return credentials.NewTLS(cfg)
}
