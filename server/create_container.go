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
	"github.com/containerd/errdefs"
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
	fmt.Fprint(os.Stdout, "Creating pause container ...\n")
	client, err := containerd.New(containerdSocket)

	if err != nil {
		return err
	}
	defer client.Close()

	ctx := namespaces.WithNamespace(context.Background(), namespace)
	fmt.Fprintf(os.Stdout, "Pulling %s....\n", pauseContainerImage)
	image, err := client.Pull(ctx, pauseContainerImage, containerd.WithPullUnpack)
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

	task, err := container.NewTask(ctx, cio.NullIO)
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

	if err := task.Start(ctx); err != nil {
		return err
	}

	pd.pauseContID = contId

	return nil
}

// creates n containers, each container joins the pause containers
// Network and IPC namespace
func (pd *PodSpec) createContainer() (string, error) {
	spec := pd.ContainerSpec
	if len(spec) == 0 {
		return "", errors.New("Spec is empty")
	}

	client, err := containerd.New(containerdSocket)
	if err != nil {
		return "", err
	}
	defer client.Close()

	for i := range spec {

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

		fmt.Fprintf(os.Stdout, "Pulling Image %s....\n", spec[i].Image)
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

		task, err := container.NewTask(ctx, cio.NullIO)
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

		if err := task.Start(ctx); err != nil {
			spec[i].down = true
			return "", err
		}
		spec[i].up = true
		spec[i].contID = contId

		fmt.Fprint(os.Stdout, "container created", "\n")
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
		if contID == "" {
			continue
		}

		container, err := client.LoadContainer(ctx, contID)
		if err != nil {
			if errdefs.IsNotFound(err) {
				continue
			}
			return "", err
		}

		task, err := container.Task(ctx, nil)
		if err == nil {
			if err := task.Kill(ctx, syscall.SIGTERM); err != nil {
				if !errdefs.IsNotFound(err) {
					return "", err
				}
			} else {
				time.Sleep(time.Second * 5)
			}

			if _, err := task.Delete(ctx); err != nil && !errdefs.IsNotFound(err) {
				return "", err
			}
		} else if !errdefs.IsNotFound(err) {
			return "", err
		}

		if err := container.Delete(ctx, containerd.WithSnapshotCleanup); err != nil && !errdefs.IsNotFound(err) {
			return "", err
		}
	}

	return pd.Name, nil
}
