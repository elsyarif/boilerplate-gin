package httpclient

import (
	"crypto/tls"

	"net/http"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
)

func NewClient(cfg *config.Config) *http.Client {
	var tlsConfig tls.Config

	if cfg.HttpClient.UseSSL {
		tlsConfig.InsecureSkipVerify = false
		tlsConfig.MinVersion = tls.VersionTLS12
		tlsConfig.CurvePreferences = []tls.CurveID{tls.CurveP521, tls.CurveP384, tls.CurveP256}
		tlsConfig.CipherSuites = []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
			tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_RSA_WITH_AES_256_CBC_SHA,
		}
	} else {
		tlsConfig.InsecureSkipVerify = cfg.HttpClient.InsecureSkipVerify
	}

	transport := &http.Transport{
		TLSClientConfig: &tlsConfig,
		//MaxIdleConns:        cfg.HttpClient.MaxIdleCon,
		//MaxIdleConnsPerHost: cfg.HttpClient.MaxIdleConPerHost,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   cfg.HttpClient.Timeout,
	}

	return client
}
