//go:build integration

package integration

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startSite(t *testing.T, ctx context.Context, env map[string]string) (testcontainers.Container, string) {
	t.Helper()
	image := os.Getenv("SITE_IMAGE")
	if image == "" {
		t.Fatal("SITE_IMAGE must be set")
	}

	container, err := testcontainers.Run(ctx, image,
		testcontainers.WithEnv(env),
		testcontainers.WithExposedPorts("8080/tcp"),
		testcontainers.WithTmpfs(map[string]string{
			"/tmp":              "rw,exec,nosuid,size=1g",
			"/home/site/.cache": "rw,exec,nosuid,size=512m",
		}),
		testcontainers.WithHostConfigModifier(func(hostConfig *container.HostConfig) {
			hostConfig.ReadonlyRootfs = true
		}),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/healthz").
				WithPort("8080/tcp").
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start site container: %v", err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(context.Background()); err != nil {
			t.Errorf("terminate site container: %v", err)
		}
	})

	endpoint, err := container.PortEndpoint(ctx, "8080/tcp", "http")
	if err != nil {
		t.Fatalf("get site endpoint: %v", err)
	}
	return container, endpoint
}

func TestDockerRateLimit(t *testing.T) {
	// Docker forwards published ports through the host or bridge gateway.
	const localProxies = "127.0.0.0/8,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,::1/128,fc00::/7"
	for _, tc := range []struct {
		name    string
		proxies string
		want    [3]string
	}{
		{"trusted", localProxies, [3]string{"29", "28", "29"}},
		{"untrusted", "", [3]string{"29", "28", "27"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			_, endpoint := startSite(t, ctx, map[string]string{
				"API_HOST":            "api.localhost",
				"HEVY_MOCK":           "true",
				"TRUSTED_PROXY_CIDRS": tc.proxies,
			})

			for i, ip := range []string{"203.0.113.1", "203.0.113.1", "203.0.113.2"} {
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/v1/spotify/now-playing", nil)
				if err != nil {
					t.Fatal(err)
				}
				req.Host = "api.localhost"
				req.Header.Set("X-Forwarded-For", ip)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatalf("request %d from %s: %v", i+1, ip, err)
				}
				_ = resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					t.Fatalf("request %d from %s: status = %d, want 200", i+1, ip, resp.StatusCode)
				}
				if got := resp.Header.Get("X-RateLimit-Remaining"); got != tc.want[i] {
					t.Fatalf("request %d from %s: remaining = %q, want %q", i+1, ip, got, tc.want[i])
				}
			}
		})
	}
}

func TestDockerHevyScrape(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()

	env := make(map[string]string)
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if ok {
			env[key] = value
		}
	}
	if env["HEVY_EMAIL"] == "" || env["HEVY_PASSWORD"] == "" {
		t.Fatal("HEVY_EMAIL and HEVY_PASSWORD must be set in the environment")
	}

	container, endpoint := startSite(t, ctx, env)
	response, err := http.Get(endpoint + "/healthz")
	if err != nil {
		t.Fatalf("check site health: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.StatusCode, http.StatusOK)
	}

	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) {
		logs, err := container.Logs(ctx)
		if err != nil {
			t.Fatalf("read site logs: %v", err)
		}
		content, readErr := io.ReadAll(logs)
		_ = logs.Close()
		if readErr != nil {
			t.Fatalf("read site logs: %v", readErr)
		}
		if strings.Contains(string(content), `"msg":"Hevy scrape completed"`) {
			return
		}
		time.Sleep(2 * time.Second)
	}

	t.Fatal("Hevy scrape did not complete before the integration test timed out")
}
