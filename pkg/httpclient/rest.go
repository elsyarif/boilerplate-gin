package httpclient

import (
	"crypto/tls"
	"encoding/json"
	"errors"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/go-resty/resty/v2"
)

type Client struct {
	cfg   *config.Config
	resty *resty.Client
}

type Interface interface {
	Post(url string, data interface{}) (*resty.Response, error)
	Get(url string, params map[string]string) (*resty.Response, error)
	Put(url string, data interface{}) (*resty.Response, error)
	Patch(url string, data interface{}) (*resty.Response, error)
}

func New(cfg *config.Config, resty *resty.Client, opts ...Options) Interface {
	c := &Client{
		cfg:   cfg,
		resty: resty,
	}

	c.resty.SetTimeout(cfg.HttpClient.Timeout)
	c.resty.SetTLSClientConfig(&tls.Config{
		// #nosec
		InsecureSkipVerify: cfg.HttpClient.InsecureSkipVerify,
	})

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *Client) Post(url string, data interface{}) (*resty.Response, error) {
	req, _ := json.Marshal(data)

	response, err := c.resty.R().SetBody(req).Post(url)
	if err != nil {
		return nil, err
	}

	if response.IsError() {
		return response, errors.New(response.String())
	}

	return response, nil
}

func (c *Client) Get(url string, params map[string]string) (*resty.Response, error) {
	req := c.resty.R()

	if len(params) > 0 {
		req.SetQueryParams(params)
	}

	response, err := req.Get(url)
	if err != nil {
		return nil, err
	}

	if response.IsError() {
		return response, errors.New(response.Status())
	}

	return response, nil
}

func (c *Client) Put(url string, data interface{}) (*resty.Response, error) {
	req, _ := json.Marshal(data)

	response, err := c.resty.R().SetBody(req).Put(url)
	if err != nil {
		return nil, err
	}

	if response.IsError() {
		return response, errors.New(response.Status())
	}

	return response, nil
}

func (c *Client) Patch(url string, data interface{}) (*resty.Response, error) {
	req, _ := json.Marshal(data)
	response, err := c.resty.R().SetBody(req).Patch(url)
	if err != nil {
		return nil, err
	}

	if response.IsError() {
		return response, errors.New(response.Status())
	}

	return response, nil
}
