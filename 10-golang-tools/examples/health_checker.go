// health_checker.go
// ─────────────────
// A production-grade HTTP health checker CLI tool written in Go.
// Checks multiple services concurrently, respects timeouts,
// outputs colored results and exits with status code for CI use.
//
// Usage:
//   go run health_checker.go -services "https://api.example.com/health,https://db.example.com/ping"
//   go run health_checker.go -file services.txt -timeout 10 -retries 3

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// ── ANSI Colors ────────────────────────────────────────────────────────────────

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorBold   = "\033[1m"
)

func green(s string) string  { return colorGreen + s + colorReset }
func red(s string) string    { return colorRed + s + colorReset }
func yellow(s string) string { return colorYellow + s + colorReset }
func bold(s string) string   { return colorBold + s + colorReset }

// ── Types ──────────────────────────────────────────────────────────────────────

type CheckResult struct {
	URL        string        `json:"url"`
	Status     string        `json:"status"`      // "healthy" | "unhealthy" | "timeout" | "error"
	StatusCode int           `json:"status_code,omitempty"`
	LatencyMs  int64         `json:"latency_ms"`
	Error      string        `json:"error,omitempty"`
	Attempts   int           `json:"attempts"`
}

type Config struct {
	URLs        []string
	Timeout     time.Duration
	Retries     int
	Concurrency int
	JSONOutput  bool
}

// ── HTTP Health Check ──────────────────────────────────────────────────────────

func checkOne(ctx context.Context, url string, timeout time.Duration, retries int) CheckResult {
	result := CheckResult{URL: url}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	for attempt := 1; attempt <= retries; attempt++ {
		result.Attempts = attempt
		start := time.Now()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			result.Status = "error"
			result.Error = fmt.Sprintf("invalid URL: %v", err)
			return result
		}
		req.Header.Set("User-Agent", "health-checker/1.0")

		resp, err := client.Do(req)
		result.LatencyMs = time.Since(start).Milliseconds()

		if err != nil {
			if strings.Contains(err.Error(), "context deadline exceeded") ||
				strings.Contains(err.Error(), "timeout") {
				result.Status = "timeout"
				result.Error = fmt.Sprintf("timeout after %v", timeout)
			} else {
				result.Status = "error"
				result.Error = err.Error()
			}
			if attempt < retries {
				time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
				continue
			}
			return result
		}

		// Read and discard body to reuse connection
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		result.StatusCode = resp.StatusCode
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			result.Status = "healthy"
			return result
		}
		result.Status = "unhealthy"
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)

		if attempt < retries {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
	}

	return result
}

// ── Concurrent Checker ─────────────────────────────────────────────────────────

func checkAll(cfg Config) []CheckResult {
	results := make([]CheckResult, len(cfg.URLs))
	sem := make(chan struct{}, cfg.Concurrency) // semaphore to limit concurrency
	var wg sync.WaitGroup

	ctx := context.Background()

	for i, url := range cfg.URLs {
		wg.Add(1)
		go func(idx int, u string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[idx] = checkOne(ctx, u, cfg.Timeout, cfg.Retries)
		}(i, url)
	}

	wg.Wait()
	return results
}

// ── Output ─────────────────────────────────────────────────────────────────────

func printText(results []CheckResult) {
	fmt.Printf("\n%s\n", bold("── Health Check Results ──"))

	healthy, unhealthy := 0, 0
	for _, r := range results {
		switch r.Status {
		case "healthy":
			healthy++
			fmt.Printf("  %s %s %s (%dms)\n",
				green("✅"),
				r.URL,
				green("healthy"),
				r.LatencyMs,
			)
		case "unhealthy":
			unhealthy++
			fmt.Printf("  %s %s %s: %s (%dms)\n",
				red("❌"),
				r.URL,
				red("unhealthy"),
				r.Error,
				r.LatencyMs,
			)
		case "timeout":
			unhealthy++
			fmt.Printf("  %s %s %s (%dms)\n",
				yellow("⏱"),
				r.URL,
				yellow("timeout"),
				r.LatencyMs,
			)
		default:
			unhealthy++
			fmt.Printf("  %s %s %s: %s\n",
				red("❌"),
				r.URL,
				red("error"),
				r.Error,
			)
		}
		if r.Attempts > 1 {
			fmt.Printf("     (took %d attempts)\n", r.Attempts)
		}
	}

	fmt.Printf("\n%s: %s healthy, %s unhealthy (of %d)\n\n",
		bold("Summary"),
		green(fmt.Sprintf("%d", healthy)),
		red(fmt.Sprintf("%d", unhealthy)),
		len(results),
	)
}

func printJSON(results []CheckResult) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(results)
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	// CLI flags
	servicesFlag := flag.String("services", "", "Comma-separated list of URLs to check")
	fileFlag := flag.String("file", "", "File with one URL per line")
	timeoutFlag := flag.Int("timeout", 10, "HTTP timeout in seconds")
	retriesFlag := flag.Int("retries", 2, "Number of retry attempts")
	concurrencyFlag := flag.Int("concurrency", 10, "Max concurrent checks")
	jsonFlag := flag.Bool("json", false, "Output JSON instead of text")
	flag.Parse()

	// Collect URLs
	var urls []string

	if *servicesFlag != "" {
		for _, u := range strings.Split(*servicesFlag, ",") {
			u = strings.TrimSpace(u)
			if u != "" {
				urls = append(urls, u)
			}
		}
	}

	if *fileFlag != "" {
		data, err := os.ReadFile(*fileFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				urls = append(urls, line)
			}
		}
	}

	// Default demo URLs if nothing provided
	if len(urls) == 0 {
		fmt.Println("No URLs provided. Running demo with public endpoints…")
		urls = []string{
			"https://httpbin.org/status/200",
			"https://httpbin.org/status/503",
			"https://httpbin.org/delay/15",  // will timeout
			"https://github.com",
		}
	}

	cfg := Config{
		URLs:        urls,
		Timeout:     time.Duration(*timeoutFlag) * time.Second,
		Retries:     *retriesFlag,
		Concurrency: *concurrencyFlag,
		JSONOutput:  *jsonFlag,
	}

	fmt.Printf("Checking %d services (timeout: %v, retries: %d)…\n",
		len(urls), cfg.Timeout, cfg.Retries)

	results := checkAll(cfg)

	if cfg.JSONOutput {
		printJSON(results)
	} else {
		printText(results)
	}

	// Exit 1 if any service is unhealthy (useful for CI pipelines)
	for _, r := range results {
		if r.Status != "healthy" {
			os.Exit(1)
		}
	}
}
