package docker

import (
	"context"
	"strings"

	"github.com/moby/moby/client"
)

type DockerClient struct {
	client *client.Client
}

func NewDockerClient() (*DockerClient, error) {
	c, err := client.New(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &DockerClient{client: c}, nil
}

func (d *DockerClient) Close() error {
	return d.client.Close()
}

func (d *DockerClient) ListAllContainers(ctx context.Context) ([]Container, error) {
	res, err := d.client.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}

	containers := make([]Container, 0, len(res.Items))
	for _, item := range res.Items {
		name := item.ID
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		containers = append(containers, Container{
			ID: item.ID, Name: name, Image: item.Image,
			State: string(item.State), Status: item.Status, Created: item.Created,
		})
	}
	return containers, nil
}
