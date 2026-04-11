<div align="center">
  <h1>🚀 High-Performance Go Proxy Server</h1>
  <p><strong>A lightning-fast, highly concurrent, and secure forward proxy written in Go.</strong></p>

  [![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
  [![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
  [![License](https://img.shields.io/badge/License-MIT-green?style=flat)](#license)
</div>

<br />

Welcome to the **High-Performance Go Proxy Server**! This project provides a robust, production-ready, and lightweight forward proxy. It is deeply optimized for high-concurrency environments, minimizing memory allocations while handling massive traffic volume seamlessly.

---

## ✨ Key Features

- ⚡ **Ultra-Fast Performance**: Built inherently with Go's lightweight concurrency model and features highly tuned HTTP transport settings.
- 🧠 **Zero Garbage Collection Strain**: Uses a customized `sync.Pool` to recycle 32KB memory buffers during high-speed asynchronous tunneling, drastically reducing CPU overhead.
- 🔒 **Secure O(1) Authentication**: Precomputed base64 Basic Auth tokens with `subtle.ConstantTimeCompare` to defend against timing attacks.
- 🌐 **Full HTTP & HTTPS Support**: Handles standard HTTP requests as well as secure HTTPS tunneling by properly answering the `CONNECT` method.
- 🛡️ **Slowloris Protection**: Enforces strict network boundaries like `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` to prevent server hanging from malicious delayed connections.
- 🐳 **Containerized & Portable**: Pre-configured `docker-compose.yml` and `Dockerfile` make deployment completely painless.

---

## 🛠️ Architecture Highlights

- **Custom HTTP Transport**: Configured with `ForceAttemptHTTP2`, large `MaxIdleConns` (up to 10,000), and custom timeouts.
- **Transparent Packet Handling**: Intelligently handles the `X-Forwarded-For` injection to maintain client IP tracking while stripping out restrictive, hop-by-hop HTTP headers.
- **Direct TCP Hijacking for HTTPS**: Safely hijacks client connections for `CONNECT` requests, establishing a strict, unbuffered, keep-alive TLS tunnel.

---

## 🚀 Quick Start

### 1. Run using Docker (Recommended)

Running the proxy is incredibly easy using the included `docker-compose.yml` file.

First, copy the example environment file and configure your credentials:
```bash
cp .env.example .env
```

**Default configuration in `.env`:**
- `PROXY_USER=pro`
- `PROXY_PASS=password`
- `PROXY_PORT=8080`

Start the proxy server in detached mode:
```bash
docker-compose up -d --build
```

### 2. Run Locally (Go execution)

If you have Go installed on your machine, you can run the server directly by supplying the required environment variables:

```bash
# Windows (PowerShell)
$env:PROXY_USER="admin"
$env:PROXY_PASS="secret_password"
$env:PROXY_PORT="8080"
go run main.go

# Linux / macOS
PROXY_USER=admin PROXY_PASS=secret_password PROXY_PORT=8080 go run main.go
```

If you don't supply `PROXY_USER` or `PROXY_PASS`, the server will spin up as an **Open Proxy** (without authentication).

---

## 🧪 Testing the Proxy

The repository includes Python testing scripts designed to vigorously test the proxy's functionality and authentication mechanisms.

1. Ensure your Python environment has `requests` and `urllib3` installed:
   ```bash
   pip install requests urllib3
   ```
2. Run the proxy test suite to ensure connection overrides and basic auth are working:
   ```bash
   python test_proxy.py
   python test.py
   ```

*Note: You may need to edit the IPs or credentials locally in `test_proxy.py` to match the exact credentials configured on your server launch.*

---

## ⚙️ Configuration Ulimits (Docker)
In high-stress deployments, file descriptors often bottleneck proxies. Our `docker-compose.yml` automatically tunes OS file descriptors:
```yaml
ulimits:
  nofile:
    soft: 65536
    hard: 65536
```
 *(Ensure your host machine allows this allocation for maximum efficiency!)*

---

## 📜 License

This project is open-sourced and readily available for modification and usage in production systems. Feel free to fork, adapt, and scale it!
