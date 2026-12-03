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
	image := env["SITE_IMAGE"]
	if image == "" {
		t.Fatal("SITE_IMAGE must be set")
	}
	if env["HEVY_EMAIL"] == "" || env["HEVY_PASSWORD"] == "" {
		t.Fatal("HEVY_EMAIL and HEVY_PASSWORD must be set in the environment")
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
