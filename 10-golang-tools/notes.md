# 🔧 Go for DevOps Tools

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Why Build DevOps Tools in Go?

| | Python | Go |
|--|--------|----|
| Distribution | Requires Python runtime | Single binary, zero deps |
| Startup | ~200ms | ~5ms |
| Concurrency | GIL limits true parallelism | True parallelism with goroutines |
| Cross-compile | Painful | `GOOS=linux GOARCH=amd64 go build` |
| Memory | Higher | ~10x lower |
| Use case | Scripts, glue code, ML | CLI tools, daemons, servers |

Go is why Docker, Kubernetes, Terraform, Prometheus, and most modern DevOps tools are written in Go.

---

## 🔑 Core Patterns for DevOps Tools

### 1. CLI Tool with Cobra
```go
// Standard Go CLI framework (used by kubectl, gh, docker)
// go get github.com/spf13/cobra

var rootCmd = &cobra.Command{
    Use:   "devtool",
    Short: "A DevOps automation tool",
}

var deployCmd = &cobra.Command{
    Use:   "deploy [service] [image]",
    Short: "Deploy a service to Kubernetes",
    Args:  cobra.ExactArgs(2),
    RunE: func(cmd *cobra.Command, args []string) error {
        service := args[0]
        image   := args[1]
        env, _  := cmd.Flags().GetString("env")
        return deploy(service, image, env)
    },
}

func init() {
    deployCmd.Flags().StringP("env", "e", "staging", "Target environment")
    rootCmd.AddCommand(deployCmd)
}
```

### 2. HTTP Server (for APIs and webhooks)
```go
// Standard library is sufficient for most DevOps APIs
package main

import (
    "encoding/json"
    "log"
    "net/http"
)

type DeployRequest struct {
    Service string `json:"service"`
    Image   string `json:"image"`
    Env     string `json:"env"`
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("POST /deploy", handleDeploy)
    mux.HandleFunc("GET /health", handleHealth)
    log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
    var req DeployRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    // trigger deployment...
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "deploying"})
}
```

### 3. Run Shell Commands from Go
```go
import (
    "bytes"
    "fmt"
    "os/exec"
)

func kubectl(args ...string) (string, error) {
    cmd := exec.Command("kubectl", args...)
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr

    if err := cmd.Run(); err != nil {
        return "", fmt.Errorf("kubectl %v: %w\nstderr: %s",
            args, err, stderr.String())
    }
    return stdout.String(), nil
}

// Usage
output, err := kubectl("get", "pods", "-n", "production", "-o", "json")
output, err  = kubectl("rollout", "status", "deployment/myapp", "--timeout=5m")
```

### 4. Read & Write Config Files
```go
import (
    "encoding/json"
    "gopkg.in/yaml.v3"
    "os"
)

type Config struct {
    Services []struct {
        Name string `yaml:"name" json:"name"`
        URL  string `yaml:"url"  json:"url"`
    } `yaml:"services" json:"services"`
    Timeout int `yaml:"timeout_seconds" json:"timeout_seconds"`
}

func loadConfig(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
```

### 5. Working with Kubernetes API (client-go)
```go
import (
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
)

func getK8sClient() (*kubernetes.Clientset, error) {
    // Load kubeconfig from ~/.kube/config
    config, err := clientcmd.BuildConfigFromFlags("", os.Getenv("KUBECONFIG"))
    if err != nil {
        return nil, err
    }
    return kubernetes.NewForConfig(config)
}

// List pods in a namespace
func listPods(client *kubernetes.Clientset, namespace string) {
    pods, err := client.CoreV1().Pods(namespace).List(context.Background(), metav1.ListOptions{})
    if err != nil {
        log.Fatal(err)
    }
    for _, pod := range pods.Items {
        fmt.Printf("%s: %s\n", pod.Name, pod.Status.Phase)
    }
}
```

---

## 📦 Project Structure for Go Tools

```
my-devtool/
├── cmd/
│   └── devtool/
│       └── main.go        ← entry point
├── internal/
│   ├── deploy/
│   │   ├── deploy.go      ← business logic
│   │   └── deploy_test.go
│   └── k8s/
│       └── client.go      ← Kubernetes client
├── pkg/
│   └── health/
│       └── checker.go     ← reusable packages (exported)
├── configs/
│   └── services.yaml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

```makefile
# Makefile
build:
    go build -ldflags="-w -s" -o bin/devtool ./cmd/devtool

build-linux:
    GOOS=linux GOARCH=amd64 go build -o bin/devtool-linux ./cmd/devtool

test:
    go test -race ./...

lint:
    golangci-lint run

release:
    goreleaser release --clean
```

---

## 🔑 Interview Questions

1. Why is Go popular for writing DevOps tools?
2. What is the difference between `internal/` and `pkg/` in Go project structure?
3. How does Go's goroutine scheduler work?
4. What is `go.sum` and why should it be committed to version control?
5. How do you cross-compile a Go binary for Linux on macOS?
6. What is `goreleaser` and what problem does it solve?
7. How would you implement graceful shutdown in a Go HTTP server?
8. What is `sync.Once` and when would you use it?
9. How do you profile a Go application? (pprof)
10. What is the `context` package and why is it important for long-running operations?
