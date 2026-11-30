<img width="124" height="124" alt="image" align="centre" src="https://github.com/user-attachments/assets/08094cc5-18c2-4b45-ad62-8d9d70dd5c10" />

A minimal Kubernetes Pod.
- It takes a yaml manifest(see ./examples/).
- Runs the pause container with shareable IPC and Network namespace.
- Takes the container details from the containerSpec from the yaml file. Creates those containers.
  Makes those containers shareable to the pause container.
