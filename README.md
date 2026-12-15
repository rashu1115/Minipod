<p align="center">
  <img src="https://github.com/user-attachments/assets/08094cc5-18c2-4b45-ad62-8d9d70dd5c10" alt="Alt text" width="400">
</p>


A minimal Kubernetes Pod.
- It takes a yaml manifest(see ./examples/).
- Runs the pause container with shareable IPC and Network namespace.
- Takes the container details from the containerSpec from the yaml file. Creates those containers.
  Makes those containers shareable to the pause container.

## Prerequisites
- Linux with Go installed
- `containerd` running at `/run/containerd/containerd.sock`

## Create your own Minipod👇

### Install the code:
```
git clone https://github.com/rashu1115/Minipod.git
cd Minipod
go build -o=minipod ./server
go build -o=minctl ./cmd
```

### Run minpd socket:
```
sudo ./minipod
```

### Create a pod using yaml file:
> Note: `minipod` uses a custom YAML schema—refer to [`./examples/example-try.yaml`](./examples/example-try.yaml) when writing your own manifest.
```
sudo ./minctl create --file <yaml-file-path>
```

### List the running pods:
```
sudo ./minctl list
```

### Delete a Pod:
```
sudo ./minctl delete <pod-name>
```

## What's Next🔮
- [ ] Support parsing multiple pods in a single YAML manifest (currently takes one pod per file)
- [ ] Accurately track live running container counts and pod status in `minctl list` (currently does not reflect real-time container exits)
- [ ] Add concurrency safety for shared pod state across concurrent requests
- [ ] Wire `commands` and `ports` from YAML into the container OCI spec
- [ ] Pod-to-pod networking (CNI / veth bridge)
- [ ] Able to run minipod as a non-root user
