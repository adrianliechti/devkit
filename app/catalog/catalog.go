package catalog

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/adrianliechti/devkit/pkg/engine"
	"github.com/adrianliechti/go-cli"
)

const (
	KindKey = "local.devkit.kind"
)

func selectContainer(ctx context.Context, client engine.Client, kind string, all bool) (engine.Container, error) {
	containers, err := client.List(ctx, engine.ListOptions{
		All: all,

		LabelSelector: map[string]string{
			KindKey: kind,
		},
	})

	if err != nil {
		return engine.Container{}, err
	}

	if len(containers) == 0 {
		return engine.Container{}, errors.New("no containers found")
	}

	picker := cli.Picker[engine.Container]{Label: "select container"}
	for _, c := range containers {
		picker.Items = append(picker.Items, cli.Choice[engine.Container]{
			Label: c.Name, Description: c.Image, Keywords: c.ID, Value: c,
		})
	}

	return picker.Select()
}

func MustContainer(ctx context.Context, client engine.Client, kind string, all bool) engine.Container {
	container, err := selectContainer(ctx, client, kind, all)

	if err != nil {
		cli.Fatal(err)
	}

	return container
}

func printContainerInfo(container engine.Container, info map[string]string) {
	title := fmt.Sprintf("%s (%s)", strings.ToUpper(container.Name), strings.ToLower(container.ID[0:12]))

	cli.Info()
	cli.Title(title)
	cli.Info()

	rowsPorts := [][]string{}

	for _, p := range container.Ports {
		if container.IPAddress == nil || p.HostPort == 0 {
			continue
		}

		rowsPorts = append(rowsPorts, []string{fmt.Sprintf("localhost:%d", p.HostPort), fmt.Sprintf("%s://%s:%d", p.Proto, container.IPAddress, p.Port)})
	}

	if len(rowsPorts) > 0 {
		cli.Table([]string{"Endpoint", "Target"}, rowsPorts)
	}

	rowsInfo := [][]string{}

	// Sort, so repeated invocations print the same rows in the same order.
	for _, k := range slices.Sorted(maps.Keys(info)) {
		rowsInfo = append(rowsInfo, []string{k, info[k]})
	}

	if len(rowsInfo) > 0 {
		if len(rowsPorts) > 0 {
			cli.Info()
		}

		cli.Table([]string{"Description", "Value"}, rowsInfo)
	}
}
