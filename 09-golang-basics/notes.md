# 🐹 Go Fundamentals

> **Difficulty:** Beginner → Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Why Go for DevOps Tools?

Go compiles to a **single static binary** with no runtime dependencies.
- Docker, Kubernetes, Terraform, Prometheus — all written in Go
- Fast startup (important for CLI tools)
- Built-in concurrency (goroutines handle thousands of tasks)
- Excellent stdlib: HTTP server, JSON, crypto, file I/O — batteries included
- Cross-compile: `GOOS=linux go build` on Mac → runs on Linux server

---

## 📖 Core Language

### Types & Variables
```go
package main

import "fmt"

func main() {
    // Inferred type
    name := "DevOps"           // string
    count := 42                // int
    rate := 3.14               // float64
    active := true             // bool

    // Explicit type
    var timeout int = 30
    var message string

    // Constants
    const MaxRetries = 3
    const (
        KB = 1024
        MB = 1024 * KB
        GB = 1024 * MB
    )

    fmt.Printf("Hello, %s! Count: %d, Rate: %.2f\n", name, count, rate)
    _ = timeout  // blank identifier: suppress "unused" error
    _ = message
}
```

### Slices & Maps
```go
// Slices (dynamic arrays)
servers := []string{"web-1", "web-2", "web-3"}
servers = append(servers, "web-4")
fmt.Println(servers[0])            // web-1
fmt.Println(servers[1:3])          // [web-2 web-3]
fmt.Println(len(servers))          // 4

// Make with capacity (avoid reallocations)
logs := make([]string, 0, 1000)
for i := 0; i < 1000; i++ {
    logs = append(logs, fmt.Sprintf("log-%d", i))
}

// Maps
config := map[string]string{
    "host": "localhost",
    "port": "5432",
    "db":   "myapp",
}

// Safe lookup
if host, ok := config["host"]; ok {
    fmt.Println("Host:", host)
}
delete(config, "db")

// Iterate
for key, value := range config {
    fmt.Printf("%s = %s\n", key, value)
}
```

### Structs & Methods
```go
type Server struct {
    Name    string
    Host    string
    Port    int
    Healthy bool
}

// Method on struct
func (s Server) Address() string {
    return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// Pointer receiver (mutates struct)
func (s *Server) MarkDown() {
    s.Healthy = false
    fmt.Printf("⚠️  %s marked as down\n", s.Name)
}

// Constructor pattern
func NewServer(name, host string, port int) *Server {
    return &Server{
        Name:    name,
        Host:    host,
        Port:    port,
        Healthy: true,
    }
}

s := NewServer("web-1", "10.0.0.1", 8080)
fmt.Println(s.Address())  // 10.0.0.1:8080
s.MarkDown()
```

### Interfaces
```go
// Interface: define behavior, not data
type HealthChecker interface {
    CheckHealth() error
    Name() string
}

// HTTP service implements HealthChecker
type HTTPService struct {
    URL string
}

func (h HTTPService) CheckHealth() error {
    resp, err := http.Get(h.URL + "/health")
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode != 200 {
        return fmt.Errorf("unhealthy: status %d", resp.StatusCode)
    }
    return nil
}

func (h HTTPService) Name() string { return h.URL }

// Function that works with ANY HealthChecker
func CheckAll(checkers []HealthChecker) {
    for _, c := range checkers {
        if err := c.CheckHealth(); err != nil {
            fmt.Printf("❌ %s: %v\n", c.Name(), err)
        } else {
            fmt.Printf("✅ %s: healthy\n", c.Name())
        }
    }
}
```

### Error Handling
```go
// Go errors are values — handle explicitly
func readConfig(path string) (map[string]string, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("readConfig: %w", err)  // wrap with context
    }
    // parse...
    return config, nil
}

// Caller decides how to handle
config, err := readConfig("/etc/myapp/config.yaml")
if err != nil {
    // Option 1: log and exit (in main)
    log.Fatalf("failed to load config: %v", err)

    // Option 2: return up the call stack
    return nil, fmt.Errorf("startup: %w", err)

    // Option 3: use default and continue
    config = defaultConfig()
}
```

### Custom Error Types
```go
type HTTPError struct {
    StatusCode int
    Message    string
}

func (e *HTTPError) Error() string {
    return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// Check error type
if errors.As(err, &HTTPError{}) {
    var httpErr *HTTPError
    errors.As(err, &httpErr)
    fmt.Println("Status:", httpErr.StatusCode)
}
```

---

## ⚡ Concurrency — Go's Superpower

### Goroutines & Channels
```go
// Goroutines: lightweight threads (~2KB stack vs ~1MB for OS thread)
// Launch 1000 goroutines with no problem

func checkService(name, url string, results chan<- string) {
    resp, err := http.Get(url)
    if err != nil {
        results <- fmt.Sprintf("❌ %s: %v", name, err)
        return
    }
    defer resp.Body.Close()
    results <- fmt.Sprintf("✅ %s: %d", name, resp.StatusCode)
}

func main() {
    services := map[string]string{
        "api":   "http://api.example.com/health",
        "auth":  "http://auth.example.com/health",
        "db":    "http://db-proxy.example.com/health",
    }

    results := make(chan string, len(services))  // buffered channel

    // Launch all checks concurrently
    for name, url := range services {
        go checkService(name, url, results)
    }

    // Collect all results
    for i := 0; i < len(services); i++ {
        fmt.Println(<-results)
    }
}
```

### sync.WaitGroup (wait for all goroutines)
```go
var wg sync.WaitGroup
var mu sync.Mutex      // protect shared state
errors := []error{}

for _, server := range servers {
    wg.Add(1)
    go func(s Server) {
        defer wg.Done()
        if err := s.Deploy(); err != nil {
            mu.Lock()
            errors = append(errors, err)
            mu.Unlock()
        }
    }(server)
}

wg.Wait()
fmt.Printf("Done. %d errors.\n", len(errors))
```

### Context — cancellation & timeouts
```go
// Every long operation should accept a context
func deployToK8s(ctx context.Context, image string) error {
    // Create a 5-minute timeout
    ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
    defer cancel()

    for {
        select {
        case <-ctx.Done():
            return fmt.Errorf("deploy timed out: %w", ctx.Err())
        default:
            if ready, _ := checkRolloutStatus(ctx, image); ready {
                return nil
            }
            time.Sleep(5 * time.Second)
        }
    }
}

// Propagate context from main
ctx := context.Background()
if err := deployToK8s(ctx, "myapp:1.2"); err != nil {
    log.Fatal(err)
}
```

---

## 🧪 Testing
```go
// server_test.go
package main

import (
    "testing"
)

func TestServerAddress(t *testing.T) {
    s := NewServer("web-1", "10.0.0.1", 8080)
    want := "10.0.0.1:8080"
    got := s.Address()
    if got != want {
        t.Errorf("Address() = %q, want %q", got, want)
    }
}

// Table-driven tests (idiomatic Go)
func TestParsePort(t *testing.T) {
    tests := []struct {
        input string
        want  int
        err   bool
    }{
        {"8080", 8080, false},
        {"0", 0, true},
        {"65536", 0, true},
        {"-1", 0, true},
    }
    for _, tc := range tests {
        t.Run(tc.input, func(t *testing.T) {
            got, err := ParsePort(tc.input)
            if (err != nil) != tc.err {
                t.Errorf("ParsePort(%q) error = %v, wantErr %v", tc.input, err, tc.err)
            }
            if got != tc.want {
                t.Errorf("ParsePort(%q) = %d, want %d", tc.input, got, tc.want)
            }
        })
    }
}
```

```bash
go test ./...           # run all tests
go test -v ./...        # verbose
go test -run TestServer # run specific test
go test -race ./...     # detect race conditions
go test -bench=.        # run benchmarks
go test -cover          # coverage
```

---

## 🔑 Interview Questions

1. What is a goroutine? How is it different from an OS thread?
2. What is the difference between a buffered and unbuffered channel?
3. How does Go handle errors? Compare to exceptions in Java/Python.
4. What is an interface in Go? Give an example.
5. What is a defer statement? When is it executed?
6. What is the Go memory model? What is a race condition?
7. When would you use a pointer receiver vs a value receiver?
8. What is the blank identifier `_` and when do you use it?
9. What does `go build -ldflags="-w -s"` do?
10. What is `context.Context` and why should you use it?
