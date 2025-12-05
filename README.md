# 📘 **HTTP Middleware**

A clean and modular Go project demonstrating how to build and chain middlewares using the standard `net/http` package.
This project includes:

* **Request Logging**
* **Rate Limiting**
* **API Key Authentication**
* **Structured Handler Routing (Go 1.22+)**
* **Secure API Key Generation**
* **Modular package design**

Perfect for anyone learning backend development with Go, or exploring how to write their own middleware stack without external frameworks.

---

## 🚀 Features

### ✅ **1. Structured Middleware Pipeline**

Each route passes through a chain of middlewares:

```
/home:
RateLimit → Logging → HomeHandler

/dashboard:
RateLimit → Logging → Auth → DashboardHandler
```

### ✅ **2. Secure API Key Authentication**

* Random API key is generated at startup using `crypto/rand`
* Passed via `Authorization: Bearer <API_KEY>` header
* Required only for protected routes

### ✅ **3. Rate Limiting (Per IP)**

* 5 requests every 10 seconds
* Implemented using a concurrency-safe in-memory map
* Returns `429 Too Many Requests` when limit is exceeded

### ✅ **4. Logging Middleware**

Logs each request:

```
[2025-01-01T12:00:00Z] GET /home
```

### ✅ **5. Clean Handlers + Routing (Go 1.22+ Path Patterns)**

Example:

```go
mux.Handle("GET /home", home)
mux.Handle("GET /dashboard", dashboard)
```

No need to manually check methods inside handlers.

---

## 📂 Project Structure

```
HTTP-Middleware/
│
├── main.go
│
├── handlers/
│   ├── home.go
│   ├── dashboard.go
│
├── middleware/
│   ├── logging.go
│   ├── auth.go
│   ├── rate_limit.go
│
└── utils/
    └── api_key.go
```

---

## 🛠 Installation & Setup

### 1. Clone the repository

```sh
git clone https://github.com/Flack74/HTTP-Middleware
cd HTTP-Middleware
```

### 2. Run the server

```sh
go run main.go
```

You will see:

```
Your API key:  c8e3a8f3a812e9b1096a5cdf7c9b56d3
Server is started at 8000
```

---

## 📡 API Endpoints

### ### **GET /home**

Public endpoint.

```
GET http://localhost:8000/home
```

Response:

```
This is the home handler.
```

---

### ### **GET /dashboard**

Protected endpoint. Requires API key.

**Header:**

```
Authorization: Bearer <API_KEY>
```

Example:

```
curl -H "Authorization: Bearer c8e3a8f3a812e9b1096a5cdf7c9b56d3" \
 http://localhost:8000/dashboard
```

Response:

```
This is the dashboard handler
```

---

## ⚠️ Rate Limiting

Each IP is allowed:

* **5 requests**
* **per 10 seconds**

After exceeding the limit:

```
HTTP 429 Too Many Requests
Too Many Requests - slow down
```

---

## 🧠 Concepts Demonstrated

This project shows:

* Middleware chaining
* Request context flow
* Handler composition
* Secure token generation
* Concurrency-safe maps + mutexes
* Modern Go 1.22 routing

These patterns are used in real frameworks like Chi, Echo, Fiber, and Gin — but implemented manually for clarity.

---

## 🤝 Contributing

Feel free to:

* Add more middleware (CORS, recovery, response timing)
* Improve handler logic
* Use this as a base for learning advanced Go backend patterns

PRs welcome!

---

## 📜 License

MIT License — free to use, modify, and learn from.

---

Made with ❤️ by <a href="https://github.com/Flack74">Flack74</a></p>
