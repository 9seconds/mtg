package config

import (
	"errors"
	"net"
	"net/url"
)

const typeProxyURLDefaultSOCKS5Port = "1080"

type TypeProxyURL struct {
	Value *url.URL
}

func (t *TypeProxyURL) Set(value string) error {
	parsedURL, err := url.Parse(value)
	if err != nil {
		return errors.New("invalid proxy URL")
	}

	if parsedURL.Host == "" {
		return errors.New("proxy URL must include a host")
	}

	switch parsedURL.Scheme {
	case "socks5", "socks5h":
	default:
		return errors.New("proxy URL must use socks5 or socks5h")
	}

	if _, _, err := net.SplitHostPort(parsedURL.Host); err != nil {
		parsedURL.Host = net.JoinHostPort(
			parsedURL.Host,
			typeProxyURLDefaultSOCKS5Port,
		)
	}

	t.Value = parsedURL

	return nil
}

func (t *TypeProxyURL) Get(defaultValue *url.URL) *url.URL {
	if t.Value == nil {
		return defaultValue
	}

	return t.Value
}

func (t *TypeProxyURL) UnmarshalText(data []byte) error {
	return t.Set(string(data))
}

func (t TypeProxyURL) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

func (t TypeProxyURL) String() string {
	if t.Value == nil {
		return ""
	}

	return t.Value.String()
}

// Endpoint returns just the scheme and host for diagnostics.
func (t TypeProxyURL) Endpoint() string {
	if t.Value == nil {
		return ""
	}
	return t.Value.Scheme + "://" + t.Value.Host
}
