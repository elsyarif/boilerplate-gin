package grpc

import (
	"crypto/tls"
	"errors"

	"net"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	cfg  *config.Config
	grpc *grpc.Server
	opts []grpc.ServerOption
}

func New(cfg *config.Config, opts ...grpc.ServerOption) *Server {
	server := &Server{
		cfg:  cfg,
		opts: opts,
	}

	if server.cfg.GrpcServer.UseSSL {
		cred := server.credentials()
		server.opts = append(server.opts, grpc.Creds(cred))
	}

	server.grpc = grpc.NewServer(server.opts...)

	return server
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.cfg.GrpcServer.Address)
	if err != nil {
		return errors.New("failed to listen")
	}

	if s.cfg.GrpcServer.WithReflection {
		reflection.Register(s.grpc)
	}

	return s.grpc.Serve(listener)
}

func (s *Server) RegisterService(register func(server *grpc.Server)) {
	register(s.grpc)
}

func (s *Server) credentials() credentials.TransportCredentials {
	pair, err := tls.LoadX509KeyPair(s.cfg.GrpcServer.SSLCert, s.cfg.GrpcServer.SSLKey)
	if err != nil {
		return nil
	}

	cfg := &tls.Config{
		Certificates: []tls.Certificate{pair},
		ClientAuth:   tls.NoClientCert,
		MinVersion:   tls.VersionTLS12,
		CipherSuites: []uint16{
			tls.TLS_RSA_WITH_AES_128_GCM_SHA256, // #nosec G402
			tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_RSA_WITH_AES_128_CBC_SHA,
			tls.TLS_RSA_WITH_AES_256_CBC_SHA,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		},
	}

	return credentials.NewTLS(cfg)
}
