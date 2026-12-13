<p align="center">
  <img src="https://github.com/user-attachments/assets/08094cc5-18c2-4b45-ad62-8d9d70dd5c10" alt="Alt text" width="400">
</p>


A minimal Kubernetes Pod.
- It takes a yaml manifest(see ./examples/).
- Runs the pause container with shareable IPC and Network namespace.
- Takes the container details from the containerSpec from the yaml file. Creates those containers.
  Makes those containers shareable to the pause container.

## Create your own Minipod👇

### Install the code:
```
git clone https://github.com/rashu1115/Minipod.git
go build -o=minipod sever/*
go build -o=minctl cmd /*
```

### Run minpd socket:
```
./minipod
```

### Create a pod using yaml file:
```
./minctl create --file <yaml-file-path>
```

### List the running pods:
```
./minctl list
```

### Delete a Pod:
```
./minctl delete <pod-name>
```
