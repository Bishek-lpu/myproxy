package main

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	user := os.Getenv("PROXY_USER")
	pass := os.Getenv("PROXY_PASS")
	port := os.Getenv("PROXY_PORT")

	if port == "" {
		port = "8080"
	}

	if user == "" || pass == "" {
		log.Println("WARNING: PROXY_USER or PROXY_PASS not set. Proxy will be accessible without authentication!")
	}

	server := &http.Server{
		Addr: ":" + port,
		Handler: &ProxyHandler{
			ExpectedUser: user,
			ExpectedPass: pass,
		},
	}

	log.Printf("Starting proxy server on port %s...", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// ProxyHandler is the custom handler for processing requests.
type ProxyHandler struct {
	ExpectedUser string
	ExpectedPass string
}

func (p *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Authentication
	if p.ExpectedUser != "" && p.ExpectedPass != "" {
		authHeader := r.Header.Get("Proxy-Authorization")
		if authHeader == "" {
			requireAuth(w)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "basic" {
			requireAuth(w)
			return
		}

		payload, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			requireAuth(w)
			return
		}

		pair := strings.SplitN(string(payload), ":", 2)
		if len(pair) != 2 {
			requireAuth(w)
			return
		}

		matchUser := subtle.ConstantTimeCompare([]byte(pair[0]), []byte(p.ExpectedUser)) == 1
		matchPass := subtle.ConstantTimeCompare([]byte(pair[1]), []byte(p.ExpectedPass)) == 1

		if !matchUser || !matchPass {
			requireAuth(w)
			return
		}
	}

	// Route based on method
	if r.Method == http.MethodConnect {
		p.handleHTTPS(w, r)
	} else {
		p.handleHTTP(w, r)
	}
}

func requireAuth(w http.ResponseWriter) {
	w.Header().Set("Proxy-Authenticate", `Basic realm="Proxy"`)
	http.Error(w, "Proxy Authentication Required", http.StatusProxyAuthRequired)
}

func (p *ProxyHandler) handleHTTP(w http.ResponseWriter, r *http.Request) {
	// Remove connection headers
	r.RequestURI = "" // RequestURI cannot be set in client requests
	delHopHeaders(r.Header)

	// Add X-Forwarded-For
	if clientIP, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		prior := r.Header.Get("X-Forwarded-For")
		if prior != "" {
			clientIP = prior + ", " + clientIP
		}
		r.Header.Set("X-Forwarded-For", clientIP)
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // Let client handle redirects
		},
	}

	resp, err := client.Do(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("Proxy error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	delHopHeaders(resp.Header)
	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("Error copying response body: %v", err)
	}
}

func (p *ProxyHandler) handleHTTPS(w http.ResponseWriter, r *http.Request) {
	destConn, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer destConn.Close()

	w.WriteHeader(http.StatusOK)

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer clientConn.Close()

	go transfer(destConn, clientConn)
	transfer(clientConn, destConn)
}

func transfer(destination io.WriteCloser, source io.ReadCloser) {
	defer destination.Close()
	defer source.Close()
	io.Copy(destination, source)
}

func copyHeaders(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

// Hop-by-hop headers
var hopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"Te", // canonicalized version of "TE"
	"Trailers",
	"Transfer-Encoding",
	"Upgrade",
}

func delHopHeaders(header http.Header) {
	for _, h := range hopHeaders {
		header.Del(h)
	}
}
