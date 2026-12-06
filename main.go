package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/containerd/containerd/namespaces"
	"github.com/containerd/containerd/pkg/cri/util"
	containerd "github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/pkg/cio"
	"github.com/containerd/containerd/v2/pkg/oci"
	"github.com/opencontainers/runtime-spec/specs-go"
	"go.yaml.in/yaml/v3"
)

var pauseContainerImage string = "registry.k8s.io/pause:3.10"
var namespace string = "minipod.io"
var containerdSocket string = "/run/containerd/containerd.sock"

type (
	upStatus   bool
	downStatus bool
)

// get container spec from the manifest
type containerSpec struct {
	up       upStatus
	down     downStatus
	Name     string   `yaml:"name"`
	Image    string   `yaml:"image"`
	Commands []string `yaml:"commands"`
	Ports    []int    `yaml:"ports"`
}

type podSpec struct {
	Name                string           `yaml:"name"`
	ContainerSpec       []*containerSpec `yaml:"containerSpec"`
	pauseContainerSpace containerd.Container
	pauseCtx            context.Context
}

type pods struct {
	PodsList []*podSpec `yaml:"pods"`
}

func main() {
	var podData *pods
	switch os.Args[1] {
	case "--file":
		filePath := os.Args[1]
		podData, err := readYAMLManifest(filePath)
		if err != 0 {
			os.Exit(err)
		}

		if err := podData.PodsList[0].runPauseContainer(); err != nil {
			fmt.Printf("err:%v", err)
			os.Exit(1)
		}

		if err := podData.PodsList[0].createContainer(); err != nil {
			fmt.Printf("err:%v", err)
			os.Exit(1)
		}
	case "list":
		if podData == nil {
			fmt.Fprint(os.Stdout, "No pods registered\n")
		} else {
			podData.listPods()
		}
	}
}

func readYAMLManifest(manifest string) (*pods, int) {
	var pd pods
	// var cnt containerSpec
	data, err := os.ReadFile(manifest)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return nil, 1
	}

	if err := yaml.Unmarshal(data, &pd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return nil, 1
	}

	return &pd, 0
}

func (pd *pods) listPods() {
	podsRegistered := len(pd.PodsList)
	for i := range podsRegistered {
		fmt.Fprint(os.Stdout, "Name\tReady\tStatus")
		fmt.Fprintf(os.Stdout, "%s\t%d\t%s", pd.PodsList[i].Name, len(pd.PodsList[i].ContainerSpec), "up")
	}
}

func (pd *podSpec) runPauseContainer() error {
	fmt.Println("Creating pause container now...")
	client, err := containerd.New(containerdSocket)

	if err != nil {
		return err
	}

	ctx := namespaces.WithNamespace(context.Background(), namespace)
	fmt.Printf("Pulling %s....", pauseContainerImage)
	image, err := client.Pull(ctx, "k8s.gcr.io/pause:3.10", containerd.WithPullUnpack)
	if err != nil {
		return err
	}
	contId := util.GenerateID()
	container, err := client.NewContainer(ctx, contId,
		containerd.WithNewSnapshot(fmt.Sprintf("%s-snapshot", contId), image),
		containerd.WithNewSpec(
			oci.WithImageConfig(image),
			oci.WithLinuxNamespace(specs.LinuxNamespace{Type: specs.IPCNamespace}),
		),
	)
	if err != nil {
		return err
	}

	task, err := container.NewTask(ctx, cio.NewCreator(cio.WithStdio))
	if err != nil {
		return err
	}

	exitStatusC, err := task.Wait(ctx)
	if err != nil {
		return err
	}
	go func() error {
		x := <-exitStatusC
		if x.Error() != nil {
			return x.Error()
		}
		return nil
	}()

	task.Start(ctx)

	defer client.Close()

	pd.pauseContainerSpace = container
	pd.pauseCtx = ctx

	fmt.Println("Container created")

	return nil
}

func (pd *podSpec) createContainer() error {
	spec := pd.ContainerSpec
	fmt.Println(len(spec))
	if len(spec) == 0 {
		return errors.New("Spec is empty")
	}
	for i := range spec {

		fmt.Println("Creating container now...")

		client, err := containerd.New(containerdSocket)

		pauseContainer, err := client.LoadContainer(pd.pauseCtx, pd.pauseContainerSpace.ID())
		if err != nil {
			return err
		}
		pauseContainerTask, err := pauseContainer.Task(pd.pauseCtx, nil)
		if err != nil {
			return err
		}

		pauseTaskIPCNamespace := fmt.Sprintf("/proc/%d/ns/ipc", pauseContainerTask.Pid())
		pauseTaskNetNamespace := fmt.Sprintf("/proc/%d/ns/net", pauseContainerTask.Pid())

		ctx := namespaces.WithNamespace(context.Background(), namespace)
		fmt.Printf("Pulling %s....", spec[i].Image)
		image, err := client.Pull(ctx, fmt.Sprintf("docker.io/library/%s", spec[i].Image), containerd.WithPullUnpack)
		if err != nil {
			return err
		}

		contId := util.GenerateID()
		container, err := client.NewContainer(ctx, contId,
			containerd.WithNewSnapshot(fmt.Sprintf("%s-snapshot", contId), image),
			containerd.WithNewSpec(
				oci.WithImageConfig(image),
				oci.WithLinuxNamespace(specs.LinuxNamespace{Type: specs.IPCNamespace, Path: pauseTaskIPCNamespace}),
				oci.WithLinuxNamespace(specs.LinuxNamespace{Type: specs.NetworkNamespace, Path: pauseTaskNetNamespace}),
			),
		)

		if err != nil {
			return err
		}

		task, err := container.NewTask(ctx, cio.NewCreator(cio.WithStdio))
		if err != nil {
			return err
		}

		exitStatusC, err := task.Wait(ctx)
		if err != nil {
			return err
		}
		go func() error {
			x := <-exitStatusC
			if x.Error() != nil {
				return x.Error()
			}
			return nil
		}()

		task.Start(ctx)
		spec[i].up = true

		defer client.Close()

		fmt.Println("Container created")
	}

	return nil
}
