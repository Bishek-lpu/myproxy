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
	"sync"
	"time"
)

// bufferPool recycles 32KB memory buffers for high-concurrency tunneling
// without putting massive strain on the Go Garbage Collector.
var bufferPool = sync.Pool{
	New: func() interface{} {
		buf := make([]byte, 32*1024)
		return &buf
	},
}

func main() {
	user := os.Getenv("PROXY_USER")
	pass := os.Getenv("PROXY_PASS")
	port := os.Getenv("PROXY_PORT")

	if port == "" {
		port = "8080"
	}

	var expectedAuthHeader string
	if user != "" && pass != "" {
		// Precompute basic auth string for O(1) comparison on every request
		authString := user + ":" + pass
		expectedAuthHeader = "Basic " + base64.StdEncoding.EncodeToString([]byte(authString))
		log.Printf("Authentication enabled. Proxy secured.")
	} else {
		log.Println("WARNING: PROXY_USER or PROXY_PASS not set. Proxy will be accessible WITHOUT authentication!")
	}

	// Highly tuned HTTP Transport for massive concurrency
	customTransport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10000,
		MaxIdleConnsPerHost:   10000,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	httpClient := &http.Client{
		Transport: customTransport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // Don't follow redirects, let the user's browser do it
		},
	}

	server := &http.Server{
		Addr: ":" + port,
		Handler: &ProxyHandler{
			ExpectedAuthHeader: expectedAuthHeader,
			Client:             httpClient,
		},
		// Hard server boundaries to prevent hanging connections (Slowloris protection)
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting ultra-fast proxy server on port %s...", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// ProxyHandler is the custom handler for processing requests.
type ProxyHandler struct {
	ExpectedAuthHeader string
	Client             *http.Client
}

func (p *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. Lightning fast O(1) Authentication check
	if p.ExpectedAuthHeader != "" {
		authHeader := r.Header.Get("Proxy-Authorization")
		if authHeader == "" || subtle.ConstantTimeCompare([]byte(authHeader), []byte(p.ExpectedAuthHeader)) != 1 {
			requireAuth(w)
			return
		}
	}

	// 2. Route based on method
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
	// Clean request format for outgoing client
	r.RequestURI = ""
	delHopHeaders(r.Header)

	// Inject X-Forwarded-For transparently
	if clientIP, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		prior := r.Header.Get("X-Forwarded-For")
		if prior != "" {
			clientIP = prior + ", " + clientIP
		}
		r.Header.Set("X-Forwarded-For", clientIP)
	}

	resp, err := p.Client.Do(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("Proxy lookup error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Wipe hop headers from the incoming response
	delHopHeaders(resp.Header)
	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)

	// For standard HTTP body copy, the Go stdlib optimizes this locally.
	// We can use standard io.Copy since HTTP payloads are typically smaller or utilize sendfile.
	if _, err := io.Copy(w, resp.Body); err != nil {
		// Log removed to avoid spam during high load broken connections
	}
}

func (p *ProxyHandler) handleHTTPS(w http.ResponseWriter, r *http.Request) {
	// TCP dial logic with strict timeout limit
	destConn, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer destConn.Close()

	if tcpConn, ok := destConn.(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
		tcpConn.SetKeepAlivePeriod(30 * time.Second)
		tcpConn.SetNoDelay(true)
	}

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

	if tcpConn, ok := clientConn.(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
		tcpConn.SetKeepAlivePeriod(30 * time.Second)
		tcpConn.SetNoDelay(true)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	// Asynchronous tunneling using shared buffer pool
	go func() {
		defer wg.Done()
		transferWithPool(destConn, clientConn)
	}()
	go func() {
		defer wg.Done()
		transferWithPool(clientConn, destConn)
	}()

	wg.Wait()
}

// transferWithPool borrows a 32KB buffer from the sync.Pool and uses it to pipe data
func transferWithPool(destination io.WriteCloser, source io.ReadCloser) {
	defer destination.Close()
	defer source.Close()

	bufPtr := bufferPool.Get().(*[]byte)
	defer bufferPool.Put(bufPtr)

	io.CopyBuffer(destination, source, *bufPtr)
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
	"Te",
	"Trailers",
	"Transfer-Encoding",
	"Upgrade",
}

func delHopHeaders(header http.Header) {
	for _, h := range hopHeaders {
		header.Del(h)
	}
}
