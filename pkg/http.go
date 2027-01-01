package pkg

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/seth-shi/go-v2ex/v2/model"
	"resty.dev/v3"
)

type ClientOption func(*resty.Client, *model.FileConfig)

// NormalizeProxyURL trims input, supports "direct"/"none" to bypass environment
// proxies, and auto-prefixes "http://" when a host:port is entered without scheme.
func NormalizeProxyURL(raw string) (proxyURL string, forceDirect bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	switch strings.ToLower(trimmed) {
	case "direct", "none", "off", "false":
		return "", true
	}
	if !strings.Contains(trimmed, "://") {
		return "http://" + trimmed, false
	}
	return trimmed, false
}

func newPooledTransport(forceDirect bool) *http.Transport {
	var tr *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		tr = base.Clone()
	} else {
		tr = &http.Transport{Proxy: http.ProxyFromEnvironment}
	}
	// Multi-node groups fetch up to 11 endpoints concurrently; keep enough idle
	// connections per host so sockets are reused instead of churning TIME_WAIT.
	tr.MaxIdleConns = 64
	tr.MaxIdleConnsPerHost = 32
	tr.IdleConnTimeout = 90 * time.Second
	if forceDirect {
		tr.Proxy = nil
	}
	return tr
}

func NewHTTPClient(conf *model.FileConfig, options ...ClientOption) *resty.Client {
	proxyURL, forceDirect := NormalizeProxyURL(conf.Proxy)
	client := resty.New().SetTransport(newPooledTransport(forceDirect))
	client.SetTimeout(time.Second * time.Duration(conf.EffectiveTimeout()))
	client.SetRedirectPolicy(resty.NoRedirectPolicy())
	client.SetLogger(RestyLogger())
	if proxyURL != "" {
		client.SetProxy(proxyURL)
	}

	// 应用所有配置选项
	for _, opt := range options {
		opt(client, conf)
	}

	return client
}

type MockRoundTripper struct {
	http.RoundTripper
	Mock func(req *http.Request, resp *http.Response)
}

func (dr MockRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	slog.Info("mock_request_url", slog.String("url", r.URL.String()))
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
	}

	if dr.Mock != nil {
		dr.Mock(r, resp)
	}

	if resp.Body == nil {
		resp.Body = http.NoBody
		resp.ContentLength = 0
	}

	return resp, nil
}
