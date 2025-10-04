package executor

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"
	"github.com/odit-bit/go-runner/pipeline"
)

type Executor struct {
	workspace string
	cli       *client.Client
}

func NewExecutor(workspacedir string) (Executor, error) {
	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return Executor{}, fmt.Errorf("failed to create docker client: %w", err)
	}

	e := Executor{
		workspace: workspacedir,
		cli:       cli,
	}

	return e, nil
}

func (e *Executor) Close() error {
	return e.cli.Close()
}

func (e *Executor) Run(ctx context.Context, def pipeline.Definition) error {
	for _, step := range def.Steps {

		imageName := step.Image //"golang:1.24-alpine"
		slog.Info("pulling image", "image", imageName)
		imageReader, err := e.cli.ImagePull(ctx, imageName, client.ImagePullOptions{})
		if err != nil {
			return fmt.Errorf("failed to pull image: %w", err)
		}
		defer imageReader.Close()
		// Pull progress
		io.Copy(os.Stdout, imageReader)

		// container config
		c := container.Config{
			Image:      imageName,
			WorkingDir: "/app",
			Tty:        false,
			Cmd: []string{
				"/bin/sh",
				"-c",
				step.Run, //"go mod tidy && go mod tidy && go test -v ./...",
			},
		}

		// host config
		slog.Info("mount", "src", e.workspace, "dst", "/app")
		hostConfig := container.HostConfig{
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeBind,
					Source: e.workspace,
					Target: "/app",
				},
			},
		}

		// create container
		slog.Info("creating container...")
		resp, err := e.cli.ContainerCreate(ctx, &c, &hostConfig, nil, nil, "")
		if err != nil {
			return fmt.Errorf("failed to create container: %w", err)
		}

		// Defer removal right after successful creation.
		defer func() {
			slog.Info("removing container...")
			if err := e.cli.ContainerRemove(ctx, resp.ID, client.ContainerRemoveOptions{}); err != nil {
				slog.Error("failed to remove container", "id", resp.ID, "error", err)
			}
		}()

		// start container
		slog.Info("starting container...")
		if err := e.cli.ContainerStart(ctx, resp.ID, client.ContainerStartOptions{}); err != nil {
			return fmt.Errorf("failed to start container: %w", err)
		}

		// wait for container to finish
		slog.Info("waiting for container to finish...")
		resC, errC := e.cli.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case res := <-resC:
			slog.Info("container exited", "status", res.StatusCode)
			if res.StatusCode != 0 {
				slog.Warn("container exited with non-zero status code", "code", res.StatusCode)
			}
		case err := <-errC:
			return fmt.Errorf("error while waiting for container: %w", err)
		}

		// get container logs
		logReader, err := e.cli.ContainerLogs(ctx, resp.ID, client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true})
		if err != nil {
			return fmt.Errorf("failed to get log from container: %w", err)
		}
		defer logReader.Close()

		fmt.Println("--- Container Logs ---")
		io.Copy(os.Stdout, logReader)
		fmt.Println("----------------------")
	}

	return nil
}
