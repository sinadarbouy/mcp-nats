package containers

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// NatsContainer represents a Nats test container
type NatsContainer struct {
	Container testcontainers.Container
	Port      string
	Host      string
}

// NewNatsContainer creates and starts a new Nats container for testing
func NewNatsContainer(ctx context.Context, t *testing.T) *NatsContainer {
	t.Helper()
	const natsPort = "4222/tcp"
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "nats:2.15.4",
			ExposedPorts: []string{natsPort},
			WaitingFor: wait.ForAll(
				wait.ForLog("Server is ready"),
				wait.ForListeningPort(natsPort),
			),
			AutoRemove: true,
			Cmd:        []string{"-js"}, // Enable JetStream
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("failed to create Nats container: %v", err)
	}

	mappedPort, err := container.MappedPort(ctx, natsPort)
	if err != nil {
		t.Fatalf("failed to get mapped port: %v", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get container host: %v", err)
	}

	return &NatsContainer{
		Container: container,
		Port:      mappedPort.Port(),
		Host:      host,
	}
}
