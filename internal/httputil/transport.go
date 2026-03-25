package httputil

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"time"
)

// ProxyFunc returns an http.Transport Proxy function that always uses the
// HTTPS_PROXY (or HTTP_PROXY) environment variable, ignoring NO_PROXY.
// This is needed because the system NO_PROXY may exclude domains (e.g.
// *.googleapis.com) that are still only reachable via the egress proxy.
func forcedProxyFunc() func(*http.Request) (*url.URL, error) {
	rawURL := os.Getenv("HTTPS_PROXY")
	if rawURL == "" {
		rawURL = os.Getenv("https_proxy")
	}
	if rawURL == "" {
		rawURL = os.Getenv("HTTP_PROXY")
	}
	if rawURL == "" {
		rawURL = os.Getenv("http_proxy")
	}
	if rawURL == "" {
		return http.ProxyFromEnvironment
	}
	proxyURL, err := url.Parse(rawURL)
	if err != nil || proxyURL.Host == "" {
		return http.ProxyFromEnvironment
	}
	return http.ProxyURL(proxyURL)
}

// NewLLMTransport creates an http.Transport suitable for LLM API calls.
// It forces use of the configured proxy, bypassing NO_PROXY restrictions,
// so that APIs like generativelanguage.googleapis.com are reachable even
// when *.googleapis.com is listed in NO_PROXY.
func NewLLMTransport() *http.Transport {
	return &http.Transport{
		Proxy: forcedProxyFunc(),
		DialContext: (&net.Dialer{
			Timeout:   300 * time.Second,
			KeepAlive: 300 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: 60 * time.Minute,
		DisableKeepAlives:     false,
	}
}
