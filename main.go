package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	namespaces "github.com/containerd/containerd/namespaces"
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
	upStatus   int
	downStatus int
)

type ports struct {
	ContainerPorts int `yaml:"containerPorts"`
}

// get container spec from the manifest
type containerSpec struct {
	up       upStatus
	down     downStatus
	Name     string   `yaml:"name"`
	Image    string   `yaml:"image"`
	Commands []string `yaml:"commands"`
	Ports    []*ports `yaml:"ports"`
}

type podSpec struct {
	Name                string           `yaml:"name"`
	ContainerSpec       []*containerSpec `yaml:"containerSpec"`
	pauseContainerSpace containerd.Container
}

func main() {
	args := os.Args
	filePath := args[1]

	output, err := readYAMLManifest(filePath)
	if err != 0 {
		os.Exit(err)
	}
	output.runPauseContainer()
	if err := output.createContainer(); err != nil {
		fmt.Printf("err:%v", err)
		os.Exit(1)
	}

	if os.Args[1] == "list" {
		fmt.Fprint(os.Stdout, "Name\tRunning")
		// listPods()
	}
}

// func listPods() int {
// 	contregistered := len(podList)
// 	return contregistered
// }

func (pd *podSpec) runPauseContainer() {
	fmt.Println("Creating pause container now...")
	client, err := containerd.New(containerdSocket)

	if err != nil {
		panic(err)
	}

	ctx := namespaces.WithNamespace(context.Background(), namespace)
	fmt.Printf("Pulling %s....", pauseContainerImage)
	image, err := client.Pull(ctx, "k8s.gcr.io/pause:3.10", containerd.WithPullUnpack)
	if err != nil {
		panic(err)
	}
	c, err := client.NewContainer(ctx, util.GenerateID(),
		containerd.WithNewSnapshot(fmt.Sprintf("%s-snapshot", pauseContainerImage), image),
		containerd.WithNewSpec(
			oci.WithImageConfig(image),
			oci.WithLinuxNamespace(specs.LinuxNamespace{Type: specs.IPCNamespace}),
		),
	)

	c.NewTask(ctx,
		cio.NewCreator(cio.WithStdio),
	)

	if err != nil {
		panic(err)
	}
	defer client.Close()

	pd.pauseContainerSpace = c

	fmt.Println("Container created")
}

func readYAMLManifest(manifest string) (*podSpec, int) {
	var pd podSpec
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

func (pd *podSpec) createContainer() error {
	cnt := &containerSpec{}
	spec := pd.ContainerSpec
	if len(spec) == 0 {
		return errors.New("Spec no found")
	}
	for i := range spec {
		cnt.Image = spec[i].Image
	}

	fmt.Println("Creating container now...")
	client, err := containerd.New(containerdSocket)
	c, err := client.LoadContainer(context.Background(), pd.pauseContainerSpace.ID())
	if err != nil {
		return err
	}
	cTask, err := c.Task(context.Background(), nil)
	if err != nil {
		return err
	}

	pauseTaskIPCNamespace := fmt.Sprintf("/proc/%d/ns/ipc", cTask.Pid())
	pauseTaskNetNamespace := fmt.Sprintf("/proc/%d/net/ns", cTask.Pid())

	ctx := namespaces.WithNamespace(context.Background(), namespace)
	fmt.Printf("Pulling %s....", cnt.Image)
	image, err := client.Pull(ctx, cnt.Image, containerd.WithPullUnpack)
	if err != nil {
		panic(err)
	}
	_, err = client.NewContainer(ctx, util.GenerateID(),
		containerd.WithNewSnapshot(fmt.Sprintf("%s-snapshot", cnt.Image), image),
		containerd.WithNewSpec(
			oci.WithImageConfig(image),
			oci.WithLinuxNamespace(specs.LinuxNamespace{Type: specs.IPCNamespace, Path: pauseTaskIPCNamespace}),
			oci.WithLinuxNamespace(specs.LinuxNamespace{Type: specs.NetworkNamespace, Path: pauseTaskNetNamespace}),
		),
	)

	//a task needs to be created

	if err != nil {
		panic(err)
	}
	defer client.Close()

	fmt.Println("Container created")

	return nil
}
