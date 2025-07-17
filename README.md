# railyard - a Docker host for macOS

railyard is an alternative to colima or Docker Desktop for macOS. It runs a small linux VM using Virtualization.framework. Directories are shared using virtiofs,
and sockets are forwarded using virtio sockets.

railyard is a work in progress. It is not yet ready for production use.

## Building railyard

The build for railyard builds virtual machine images for both architectures, this in itself requires a Docker daemon running. railyard is frequently tested
by building railyard on itself. However, for first build, you will need another Docker daemon running.

Basic build:
```
go run ./build pkg
```

This will build the .pkg file for the host architecture. A more complex build:

```
go run ./build -arch all pkg zip
```

This will build the .pkg and .zip files for all architectures.

## Running railyard

Install railyard to your chosen location and run

`bin/railyard vm enable`

This will set up a basic VM (in `~/Library/Application Support/railyard`) and create a launchd service to run it. A new docker context will be created for
railyard. When you run docker commands that use the docker daemon for this context, railyard will automatically start the VM and forward the connection. If no
containers are running and nothing is connected to the docker socket, railyard will shut down the VM after a short period of inactivity.

The railyard binary can be used in place of `docker` to run commands. In addition to the standard docker commands, railyard has a `vm` command to manage the VM.
