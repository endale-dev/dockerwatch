package docker

import (
	"context"
	"fmt"

	"github.com/moby/moby/client"
)

type Image struct {
	ID      string   `json:"id"`
	Tags    []string `json:"tags"`
	Size    int64    `json:"size"`
	Created int64    `json:"created"`
}

func (d *DockerClient) ListImages(ctx context.Context) ([]Image, error) {
	result, err := d.client.ImageList(ctx, client.ImageListOptions{})
	if err != nil {
		return nil, err
	}
	images := make([]Image, 0, len(result.Items))
	for _, item := range result.Items {
		images = append(images, Image{ID: item.ID, Tags: item.RepoTags, Size: item.Size, Created: item.Created})
	}
	return images, nil
}

func (d *DockerClient) ContainerAction(ctx context.Context, id, action string) error {
	var err error
	timeout := 10
	switch action {
	case "start":
		_, err = d.client.ContainerStart(ctx, id, client.ContainerStartOptions{})
	case "stop":
		_, err = d.client.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: &timeout})
	case "restart":
		_, err = d.client.ContainerRestart(ctx, id, client.ContainerRestartOptions{Timeout: &timeout})
	case "pause":
		_, err = d.client.ContainerPause(ctx, id, client.ContainerPauseOptions{})
	case "resume":
		_, err = d.client.ContainerUnpause(ctx, id, client.ContainerUnpauseOptions{})
	default:
		return fmt.Errorf("unsupported container action: %s", action)
	}
	return err
}

func (d *DockerClient) RemoveImage(ctx context.Context, id string) error {
	_, err := d.client.ImageRemove(ctx, id, client.ImageRemoveOptions{})
	return err
}
