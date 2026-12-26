package config_test

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/9seconds/mtg/v2/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type typeProxyURLTestStruct struct {
	Value config.TypeProxyURL `json:"value"`
}

type ProxyURLTestSuite struct {
	suite.Suite
}

func (suite *ProxyURLTestSuite) TestUnmarshalFail() {
	testData := []string{
		"",
		"socks5://",
		"://lala",
		"/path",
	}

	for _, v := range testData {
		data, err := json.Marshal(map[string]string{
			"value": v,
		})
		suite.NoError(err)

		suite.T().Run(v, func(t *testing.T) {
			assert.Error(t, json.Unmarshal(data, &typeProxyURLTestStruct{}))
		})
	}
}

func (suite *ProxyURLTestSuite) TestUnmarshalOk() {
	testData := map[string]string{
		"socks5://127.0.0.1/?open_threshold=1": "socks5://127.0.0.1:1080/?open_threshold=1",
		"socks5://127.0.0.1:80":                "socks5://127.0.0.1:80",
	}

	for k, v := range testData {
		value := v

		data, err := json.Marshal(map[string]string{
			"value": k,
		})
		suite.NoError(err)

		suite.T().Run(k, func(t *testing.T) {
			testStruct := &typeProxyURLTestStruct{}
			assert.NoError(t, json.Unmarshal(data, testStruct))

			parsed, _ := url.Parse(value)

			assert.Equal(t, parsed.Scheme, testStruct.Value.Get(nil).Scheme)
			assert.Equal(t, parsed.Host, testStruct.Value.Get(nil).Host)
			assert.Equal(t, parsed.RawQuery, testStruct.Value.Get(nil).RawQuery)
			assert.Equal(t, parsed.Path, testStruct.Value.Get(nil).Path)
		})
	}
}

func (suite *ProxyURLTestSuite) TestMarshalOk() {
	parsed, _ := url.Parse("socks5://127.0.0.1:1080?open_threshold=1")
	testStruct := &typeProxyURLTestStruct{
		Value: config.TypeProxyURL{
			Value: parsed,
		},
	}

	encodedJSON, err := json.Marshal(testStruct)
	suite.NoError(err)
	suite.JSONEq(`{"value": "socks5://127.0.0.1:1080?open_threshold=1"}`,
		string(encodedJSON))
}

func (suite *ProxyURLTestSuite) TestGet() {
	emptyURL := &url.URL{}

	value := config.TypeProxyURL{}
	suite.Equal(emptyURL, value.Get(emptyURL))

	value.Value = &url.URL{}
	suite.Equal(value.Value, value.Get(emptyURL))
}

func TestTypeProxyURL(t *testing.T) {
	t.Parallel()
	suite.Run(t, &ProxyURLTestSuite{})
}

func TestProxyURLInvalidInput(t *testing.T) {
	for _, raw := range []string{
		"socks5://example:placeholder@localhost:bad",
		"socks5:example:placeholder",
		"placeholder://localhost",
	} {
		var proxy config.TypeProxyURL
		err := proxy.Set(raw)
		if err == nil || strings.Contains(err.Error(), "placeholder") {
			t.Error("expected a parse error without the supplied credentials")
		}
	}
}

func TestProxyURLEndpoint(t *testing.T) {
	var proxy config.TypeProxyURL
	if proxy.Endpoint() != "" {
		t.Error("an unset proxy must not have a diagnostic endpoint")
	}

	raw := "socks5h://example:placeholder@[::1]:1080/path?q=sample#fragment"
	if err := proxy.Set(raw); err != nil {
		t.Fatal("failed to parse test URL")
	}
	if proxy.Endpoint() != "socks5h://[::1]:1080" || proxy.String() != raw {
		t.Error("expected only scheme and host for display and the original URL for dialing")
	}
}
