package proxy

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

// Proxy handles forwarding requests to backend servers.
type Proxy struct {
	target *url.URL
	proxy  *httputil.ReverseProxy
}

// NewProxy creates a reverse proxy for the given backend URL.
func NewProxy(targetURL string) (*Proxy, error) {

	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid backend URL: %w", err)
	}

	if target.Scheme != "http" && target.Scheme != "https" {
		return nil, fmt.Errorf("unsupported backend URL scheme")
	}

	if target.Host == "" {
		return nil, fmt.Errorf("backend URL must contain a host")
	}

	reverseProxy := httputil.NewSingleHostReverseProxy(target)

	originalDirector := reverseProxy.Director

	reverseProxy.Director = func(req *http.Request) {
		originalDirector(req)

		req.Header.Set("X-Gateway", "API-Rate-Limiting-Gateway")
	}

	reverseProxy.Transport = &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
	}

	reverseProxy.ErrorHandler = func(
		w http.ResponseWriter,
		r *http.Request,
		err error,
	) {
		log.Printf("Reverse proxy error: %v", err)
		http.Error(
			w,
			"Backend service unavailable",
			http.StatusBadGateway,
		)
	}

	return &Proxy{
		target: target,
		proxy:  reverseProxy,
	}, nil
}

// ServeHTTP forwards the request to the backend.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.proxy.ServeHTTP(w, r)
}
