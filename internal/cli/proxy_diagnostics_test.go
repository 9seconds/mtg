package cli

import (
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/9seconds/mtg/v2/internal/config"
	"github.com/9seconds/mtg/v2/mtglib"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestDoctorProxyHeader(t *testing.T) {
	var proxy config.TypeProxyURL
	raw := "socks5h://example:placeholder@[::1]:1080/path?q=sample#fragment"
	if err := proxy.Set(raw); err != nil {
		t.Fatal("failed to parse test URL")
	}

	var out strings.Builder
	writeProxyHeader(&out, proxy)
	if out.String() != "Validate network connectivity with proxy socks5h://[::1]:1080\n" {
		t.Error("expected a diagnostic header containing only the endpoint")
	}
	if proxy.String() != raw {
		t.Error("printing the header changed the proxy URL")
	}
}

// The invalid dialer stops startup before any network access. The logger
// has already been initialized and must not dump the configuration.
func TestStartupDiagnostics(t *testing.T) {
	var conf config.Config
	conf.Debug.Value = true
	conf.DomainFrontingIP.Value = net.IPv4(127, 0, 0, 1)
	secret := mtglib.GenerateSecret("example.org")
	conf.Secret = secret
	conf.Network.Proxies = []config.TypeProxyURL{{Value: &url.URL{
		Scheme: "unsupported", Host: "localhost:1080",
		User: url.UserPassword("example-user", "placeholder"), RawQuery: "q=sample",
	}}}

	out, err := os.CreateTemp(t.TempDir(), "output")
	require.NoError(t, err)
	defer out.Close() //nolint: errcheck

	stdout := os.Stdout
	level, timeFormat := zerolog.GlobalLevel(), zerolog.TimeFieldFormat
	levelName, timestamp := zerolog.LevelFieldName, zerolog.TimestampFieldName
	defer func() {
		os.Stdout = stdout
		zerolog.SetGlobalLevel(level)
		zerolog.TimeFieldFormat = timeFormat
		zerolog.LevelFieldName, zerolog.TimestampFieldName = levelName, timestamp
	}()
	os.Stdout = out
	err = runProxy(&conf, "test")
	os.Stdout = stdout
	if err == nil || !strings.Contains(err.Error(), "unsupported://localhost:1080") {
		t.Fatal("missing endpoint in the proxy dialer error")
	}
	_, seekErr := out.Seek(0, io.SeekStart)
	require.NoError(t, seekErr)
	data, readErr := io.ReadAll(out)
	require.NoError(t, readErr)
	if !strings.Contains(string(data), "domain-fronting-ip") {
		t.Fatal("missing startup warning in captured output")
	}
	combined := string(data) + err.Error()
	for _, value := range []string{secret.String(), secret.Hex(), "example-user", "placeholder", "q=sample"} {
		if strings.Contains(combined, value) {
			t.Fatal("startup diagnostics included a secret or proxy credentials")
		}
	}
}
