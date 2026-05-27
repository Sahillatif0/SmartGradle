package proxy

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

type ProxyServer struct {
	Port     int
	Upstream string
	server   *http.Server
}

func NewProxyServer(port int, upstream string) *ProxyServer {
	return &ProxyServer{
		Port:     port,
		Upstream: upstream,
	}
}

func (p *ProxyServer) Start() error {
	upstreamURL, err := url.Parse(p.Upstream)
	if err != nil {
		return fmt.Errorf("invalid upstream URL: %w", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(upstreamURL)
	proxy.Transport = &http.Transport{
		MaxIdleConns:        100,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:    false,
		MaxIdleConnsPerHost: 10,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", p.logRequest(proxy.ServeHTTP))

	addr := fmt.Sprintf(":%d", p.Port)
	p.server = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	log.Printf("Proxy server starting on http://localhost%s", addr)
	log.Printf("Forwarding to %s", p.Upstream)

	return p.server.ListenAndServe()
}

func (p *ProxyServer) Stop() error {
	if p.server != nil {
		return p.server.Close()
	}
	return nil
}

func (p *ProxyServer) logRequest(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		handler(w, r)
		log.Printf("%s %s %s %v", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
	}
}
