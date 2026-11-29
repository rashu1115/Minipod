<img width="612" height="512" alt="image" src="https://github.com/user-attachments/assets/a9eec975-8e47-44f1-9cff-e2fcf03aa5a6" />

A minimal Kubernetes Pod.
- It takes a yaml manifest(see (./examples/).
- Runs the pause container with shareable IPC and Network namespace.
- Takes the container details from the containerSpec from the yaml file. Creates those containers.
  Makes those containers shareable to the pause container.
