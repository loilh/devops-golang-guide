// k8s-deploy-tool
// ─────────────────
// A Go CLI tool to deploy, check status, and roll back Kubernetes deployments.
// More ergonomic than raw kubectl for common deployment workflows.
//
// Usage:
//   go run main.go deploy myapp myapp:1.2 --env production
//   go run main.go status myapp --namespace production
//   go run main.go rollback myapp --namespace production
//   go run main.go check https://api.myapp.com/health

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ── Types ──────────────────────────────────────────────────────────────────────

type DeployOptions struct {
	Service   string
	Image     string
	Namespace string
	Timeout   time.Duration
	DryRun    bool
}

type RolloutStatus struct {
	Deployment  string
	Namespace   string
	Ready       bool
	Available   int32
	Desired     int32
	UpdatedReplicas int32
	Message     string
}

// ── kubectl wrapper ────────────────────────────────────────────────────────────

func kubectl(args ...string) (string, error) {
	cmd := exec.Command("kubectl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("kubectl %s: %w\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

func kubectlSilent(args ...string) error {
	_, err := kubectl(args...)
	return err
}

// ── Deploy ────────────────────────────────────────────────────────────────────

func deploy(opts DeployOptions) error {
	fmt.Printf("🚀 Deploying %s → %s (namespace: %s)\n", opts.Service, opts.Image, opts.Namespace)

	if opts.DryRun {
		fmt.Printf("   [DRY RUN] Would run: kubectl set image deployment/%s app=%s -n %s\n",
			opts.Service, opts.Image, opts.Namespace)
		return nil
	}

	// Set the new image
	_, err := kubectl("set", "image",
		fmt.Sprintf("deployment/%s", opts.Service),
		fmt.Sprintf("app=%s", opts.Image),
		"-n", opts.Namespace,
	)
	if err != nil {
		return fmt.Errorf("failed to set image: %w", err)
	}

	// Annotate with deployment info (for audit trail)
	_, _ = kubectl("annotate", "deployment", opts.Service,
		fmt.Sprintf("deployment-tool/image=%s", opts.Image),
		fmt.Sprintf("deployment-tool/deployed-at=%s", time.Now().UTC().Format(time.RFC3339)),
		"--overwrite",
		"-n", opts.Namespace,
	)

	// Wait for rollout
	fmt.Printf("⏳ Waiting for rollout (timeout: %v)…\n", opts.Timeout)
	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Rollout timed out → auto-rollback
			fmt.Printf("❌ Rollout timed out! Rolling back…\n")
			if rbErr := rollback(opts.Service, opts.Namespace); rbErr != nil {
				return fmt.Errorf("rollout timeout AND rollback failed: %w", rbErr)
			}
			fmt.Printf("✅ Rolled back successfully\n")
			return fmt.Errorf("deployment timed out after %v", opts.Timeout)

		case <-ticker.C:
			status, err := getRolloutStatus(opts.Service, opts.Namespace)
			if err != nil {
				continue
			}
			fmt.Printf("   Pods: %d/%d ready\n", status.Available, status.Desired)
			if status.Ready {
				fmt.Printf("✅ Deployment successful! %d/%d pods running %s\n",
					status.Available, status.Desired, opts.Image)
				return nil
			}
		}
	}
}

// ── Status ────────────────────────────────────────────────────────────────────

func getRolloutStatus(service, namespace string) (RolloutStatus, error) {
	out, err := kubectl("get", "deployment", service,
		"-n", namespace,
		"-o", "json",
	)
	if err != nil {
		return RolloutStatus{}, err
	}

	var obj map[string]any
	if err := json.Unmarshal([]byte(out), &obj); err != nil {
		return RolloutStatus{}, err
	}

	spec, _ := obj["spec"].(map[string]any)
	status, _ := obj["status"].(map[string]any)

	desired := int32(1)
	if r, ok := spec["replicas"].(float64); ok {
		desired = int32(r)
	}
	available := int32(0)
	if a, ok := status["availableReplicas"].(float64); ok {
		available = int32(a)
	}
	updated := int32(0)
	if u, ok := status["updatedReplicas"].(float64); ok {
		updated = int32(u)
	}

	return RolloutStatus{
		Deployment:      service,
		Namespace:       namespace,
		Ready:           available >= desired && updated >= desired,
		Available:       available,
		Desired:         desired,
		UpdatedReplicas: updated,
	}, nil
}

func printStatus(service, namespace string) error {
	status, err := getRolloutStatus(service, namespace)
	if err != nil {
		return err
	}

	icon := "✅"
	if !status.Ready {
		icon = "⚠️ "
	}

	fmt.Printf("\n%s Deployment Status: %s (namespace: %s)\n", icon, service, namespace)
	fmt.Printf("   Ready:    %d / %d pods\n", status.Available, status.Desired)
	fmt.Printf("   Updated:  %d pods\n", status.UpdatedReplicas)

	// Show recent events
	events, err := kubectl("get", "events",
		"--field-selector", fmt.Sprintf("involvedObject.name=%s", service),
		"-n", namespace,
		"--sort-by=.lastTimestamp",
	)
	if err == nil && events != "" {
		fmt.Printf("\n   Recent events:\n")
		lines := strings.Split(events, "\n")
		for i, line := range lines {
			if i > 0 && i <= 5 { // skip header, show last 5
				fmt.Printf("   %s\n", line)
			}
		}
	}
	return nil
}

// ── Rollback ──────────────────────────────────────────────────────────────────

func rollback(service, namespace string) error {
	fmt.Printf("↩️  Rolling back %s in %s…\n", service, namespace)
	_, err := kubectl("rollout", "undo",
		fmt.Sprintf("deployment/%s", service),
		"-n", namespace,
	)
	return err
}

// ── URL Health Check ──────────────────────────────────────────────────────────

func checkURL(url string, retries int, timeout time.Duration) error {
	client := &http.Client{Timeout: timeout}
	for i := 1; i <= retries; i++ {
		start := time.Now()
		resp, err := client.Get(url)
		latency := time.Since(start)
		if err != nil {
			fmt.Printf("   Attempt %d/%d: error — %v\n", i, retries, err)
			time.Sleep(2 * time.Second)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fmt.Printf("✅ %s → HTTP %d (%dms)\n", url, resp.StatusCode, latency.Milliseconds())
			return nil
		}
		fmt.Printf("   Attempt %d/%d: HTTP %d (%dms)\n", i, retries, resp.StatusCode, latency.Milliseconds())
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("health check failed after %d attempts", retries)
}

// ── Main ──────────────────────────────────────────────────────────────────────

func usage() {
	fmt.Printf(`k8s-deploy-tool — Kubernetes deployment helper

Commands:
  deploy   <service> <image>  Deploy a new image to a deployment
  status   <service>          Show rollout status
  rollback <service>          Roll back to previous version
  check    <url>              HTTP health check a URL

Flags:
  -namespace string   Kubernetes namespace (default: default)
  -timeout  int       Rollout timeout in seconds (default: 300)
  -dry-run            Show what would happen without making changes

Examples:
  go run main.go deploy myapp myapp:1.2 -namespace production
  go run main.go status myapp -namespace production
  go run main.go rollback myapp -namespace production
  go run main.go check https://api.example.com/health
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	flags := flag.NewFlagSet(cmd, flag.ExitOnError)
	namespace := flags.String("namespace", "default", "Kubernetes namespace")
	timeoutSec := flags.Int("timeout", 300, "Rollout timeout in seconds")
	dryRun := flags.Bool("dry-run", false, "Dry run mode")
	flags.Parse(os.Args[2:])

	args := flags.Args()
	timeout := time.Duration(*timeoutSec) * time.Second

	var err error
	switch cmd {
	case "deploy":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: deploy <service> <image>")
			os.Exit(1)
		}
		err = deploy(DeployOptions{
			Service:   args[0],
			Image:     args[1],
			Namespace: *namespace,
			Timeout:   timeout,
			DryRun:    *dryRun,
		})

	case "status":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "Usage: status <service>")
			os.Exit(1)
		}
		err = printStatus(args[0], *namespace)

	case "rollback":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "Usage: rollback <service>")
			os.Exit(1)
		}
		err = rollback(args[0], *namespace)

	case "check":
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "Usage: check <url>")
			os.Exit(1)
		}
		err = checkURL(args[0], 3, 10*time.Second)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// Helper: discard output
func init() {
	_ = io.Discard
}
