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

type PodSpec struct {
	Name                string           `yaml:"name"`
	ContainerSpec       []*containerSpec `yaml:"containerSpec"`
	pauseContainerSpace containerd.Container
	pauseCtx            context.Context
}

type Pod struct {
	Pods []*PodSpec `yaml:"pods"`
}

// Takes in the filepath, converts the yaml file to Go struct
func readYAMLManifest(manifest string) (*Pod, error) {
	var pd Pod
	// var cnt containerSpec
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

	pd.pauseContainerSpace = container
	pd.pauseCtx = ctx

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

		pauseContainer, err := client.LoadContainer(pd.pauseCtx, pd.pauseContainerSpace.ID())
		if err != nil {
			spec[i].down = true
			return "", err
		}
		pauseContainerTask, err := pauseContainer.Task(pd.pauseCtx, nil)
		if err != nil {
			spec[i].down = true
			return "", err
		}

		pauseTaskIPCNamespace := fmt.Sprintf("/proc/%d/ns/ipc", pauseContainerTask.Pid())
		pauseTaskNetNamespace := fmt.Sprintf("/proc/%d/ns/net", pauseContainerTask.Pid())

		ctx := namespaces.WithNamespace(context.Background(), namespace)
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

		defer client.Close()

		fmt.Println("Container created")
	}

	return fmt.Sprintf("pods/%s created successfully", pd.Name), nil
}

// Lists the pods and the associated number of the running containers with it
// func (pd *Pod) listPods() {
// 	pods := make(map[string]map[int]string, 0)

// 	podsRegistered := len(pd.Pods)
// 	for i := range podsRegistered {
// 		r := 0
// 		for j := range pd.Pods[i].ContainerSpec {
// 			if pd.Pods[i].ContainerSpec[j].up == true {
// 				r++
// 			}
// 		}
// 		pods[pd.Pods[i].Name] = r
// 		status = append(status, "up")
// 	}

// 	return pods, ready, status
// }

func (pd *Pod) deleteContainer(pod string) (string, error) {
	for i := range pd.Pods {
		if pd.Pods[i].Name == pod {
			break
		} else {
			return "Given pod does not exist", nil
		}
	}
	return "", nil
}
