package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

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
	contID   string
}

type PodSpec struct {
	Name          string           `yaml:"name"`
	ContainerSpec []*containerSpec `yaml:"containerSpec"`
	pauseContID   string
}

// Takes in the filepath, converts the yaml file to Go struct
func readYAMLManifest(manifest string) (*PodSpec, error) {
	var pd PodSpec
	data, err := os.ReadFile(manifest)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, &pd); err != nil {
		return nil, err
	}

	return &pd, nil
}

// Sets up the Pause container
func (pd *PodSpec) runPauseContainer() error {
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

	pd.pauseContID = contId

	fmt.Println("Container created")

	return nil
}

// creates n containers, each container joins the pause containers
// Network and IPC namespace
func (pd *PodSpec) createContainer() (string, error) {
	spec := pd.ContainerSpec
	fmt.Println(len(spec))
	if len(spec) == 0 {
		return "", errors.New("Spec is empty")
	}
	for i := range spec {

		fmt.Println("Creating container now...")

		client, err := containerd.New(containerdSocket)
		if err != nil {
			return "", err
		}

		ctx := namespaces.WithNamespace(context.Background(), namespace)

		pauseContainer, err := client.LoadContainer(ctx, pd.pauseContID)
		if err != nil {
			spec[i].down = true
			return "", err
		}
		pauseContainerTask, err := pauseContainer.Task(ctx, nil)
		if err != nil {
			spec[i].down = true
			return "", err
		}

		pauseTaskIPCNamespace := fmt.Sprintf("/proc/%d/ns/ipc", pauseContainerTask.Pid())
		pauseTaskNetNamespace := fmt.Sprintf("/proc/%d/ns/net", pauseContainerTask.Pid())

		fmt.Printf("Pulling %s....", spec[i].Image)
		image, err := client.Pull(ctx, fmt.Sprintf("docker.io/library/%s", spec[i].Image), containerd.WithPullUnpack)
		if err != nil {
			spec[i].down = true
			return "", err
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
			spec[i].down = true
			return "", err
		}

		task, err := container.NewTask(ctx, cio.NewCreator(cio.WithStdio))
		if err != nil {
			spec[i].down = true
			return "", err
		}

		exitStatusC, err := task.Wait(ctx)
		if err != nil {
			spec[i].down = true
			return "", err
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
		spec[i].contID = contId

		defer client.Close()

		fmt.Println("Container created")
	}

	return pd.Name, nil
}

func (pd *PodSpec) deleteContainer() (string, error) {
	client, err := containerd.New(containerdSocket)
	if err != nil {
		return "", err
	}
	defer client.Close()

	ctx := namespaces.WithNamespace(context.Background(), namespace)

	ids := make([]string, 0, len(pd.ContainerSpec)+1)
	for i := range pd.ContainerSpec {
		ids = append(ids, pd.ContainerSpec[i].contID)
	}
	if pd.pauseContID != "" {
		ids = append(ids, pd.pauseContID)
	}

	for _, contID := range ids {
		container, err := client.LoadContainer(ctx, contID)
		if err != nil {
			return "", err
		}

		task, err := container.Task(ctx, nil)
		if err == nil {
			if err := task.Kill(ctx, syscall.SIGTERM); err != nil {
				return "", err
			}

			time.Sleep(time.Second * 5)

			if _, err := task.Delete(ctx); err != nil {
				return "", err
			}
		}

		if err := container.Delete(ctx, containerd.WithSnapshotCleanup); err != nil {
			return "", err
		}

		*pd = PodSpec{}
	}

	return pd.Name, nil
}
