package httpclient

import (
	"time"
)

type Options func(*Client)

func ContentType(contentType string) Options {
	if contentType == "" {
		contentType = "application/json"
	}

	return func(c *Client) {
		c.resty.SetHeader("Content-Type", contentType)
	}
}

func Header(key, value string) Options {
	return func(c *Client) {
		c.resty.Header.Set(key, value)
	}
}

func Retry(retry int, waitTime time.Duration) Options {
	return func(c *Client) {
		c.resty.SetRetryCount(retry).
			SetRetryWaitTime(waitTime)
	}
}

func Proxy(proxyUrl string) Options {
	return func(c *Client) {
		c.resty.SetProxy(proxyUrl)
	}
}
