package httpserver

import (
	"crypto/tls"
	"net"
	"net/http"
	"time"
)

type Options func(*Server)

// Port sets the address and port for the server.
func Port(host, port string) Options {
	return func(s *Server) {
		s.server.Addr = net.JoinHostPort(host, port)
	}
}

// ReadTimeout sets the maximum duration for reading the entire request, including the body, for the HTTP server.
func ReadTimeout(timeout time.Duration) Options {
	return func(s *Server) {
		s.server.ReadTimeout = timeout
	}
}

// WriteTimeout sets the write timeout for the HTTP server.
func WriteTimeout(timeout time.Duration) Options {
	return func(s *Server) {
		s.server.WriteTimeout = timeout
	}
}

// ShutdownTimeout configures the duration the server will wait for active connections to close before shutting down.
func ShutdownTimeout(timeout time.Duration) Options {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}

// UseSsl configures the server to use SSL with specified TLS settings for preproduction or production environments.
func UseSsl() Options {
	return func(s *Server) {
		if !s.cfg.HttpServer.UseHttp2 {
			s.server.TLSNextProto = make(map[string]func(*http.Server, *tls.Conn, http.Handler), 0)
		}
		if s.cfg.HttpServer.UseSSL && s.cfg.App.Environment == "preproduction" || s.cfg.App.Environment == "production" {
			cfgClient := &tls.Config{
				MinVersion:       tls.VersionTLS12,
				CurvePreferences: []tls.CurveID{tls.CurveP521, tls.CurveP384, tls.CurveP256},
				CipherSuites: []uint16{
					tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
					// #nosec
					tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
					// #nosec
					tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
					tls.TLS_RSA_WITH_AES_256_CBC_SHA,
					// Best disabled, as they don't provide Forward Secrecy,
					tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
					tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
				},
			}
			s.server.TLSConfig = cfgClient
		}
	}
}
