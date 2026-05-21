# Prerequisites
## Used tools
These tools will need to be installed and working for this Hackathon.
- [Tilt](https://docs.tilt.dev/install.html)
- [Kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installing-from-release-binaries)
- [Kubebuilder](https://book.kubebuilder.io/quick-start)
- [Kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/)
- [Docker](https://docs.docker.com/engine/install/)
- Golang > 1.23

Ensure the Docker engine is running and your user is in the docker group, and the commands all work by getting the version of the tool.

```bash
tilt version
kind version
kubebuilder version
kubectl version
docker version
docker ps
go version
```

Optional:
Install the autocompletion for kubectl with [this manual](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_completion/)

## Documentation
Kubernetes documentation is very complete. Use the documentation to search the commands and specification if needed: [Documentation](https://kubernetes.io/docs/concepts/)

## Environment
Create a new folder outside your editor.

```bash
mkdir -p ~/git/hackathon
```

This folder needs to be empty when we start with our scripts, otherwise some of the next steps will fail.

# Local Kubernetes cluster
Create a local Kubernetes cluster with a local registry using the script in the hack folder to run a cluster locally on Docker (Kubernetes In Docker)
```bash
hack/kind-install.sh
```
This script will run a config and set up a local registry in Docker. After this session, play with the config to make a HA control plane with three control planes and recreate the cluster.

After this script, when running this command, you should be seeing an active Kubernetes cluster with a total of three nodes. One control plane and two worker nodes.
Kind sets the Kubernetes context automatically, so no kubectl config altering is needed.
```bash
kubectl get node
```
```terminaloutput
NAME                          STATUS   ROLES           AGE   VERSION
hackathon-test-control-plane   Ready    control-plane   89s   v1.35.0
hackathon-test-worker          Ready    <none>          75s   v1.35.0
hackathon-test-worker2         Ready    <none>          75s   v1.35.0
```
The nodes should show up in Docker as will
```bash
docker ps
```
With an output similar to the one below:
```terminaloutput
CONTAINER ID   IMAGE                  COMMAND                  CREATED          STATUS          PORTS                       NAMES
acbcb93f0ccf   kindest/node:v1.35.0   "/usr/local/bin/entr…"   30 seconds ago   Up 29 seconds                               hackathon-test-worker2
2726484c8798   kindest/node:v1.35.0   "/usr/local/bin/entr…"   30 seconds ago   Up 29 seconds                               hackathon-test-worker
f5c246bba652   kindest/node:v1.35.0   "/usr/local/bin/entr…"   30 seconds ago   Up 29 seconds   127.0.0.1:34445->6443/tcp   hackathon-test-control-plane
70948ce45d84   registry:2             "/entrypoint.sh /etc…"   6 weeks ago      Up 7 hours      127.0.0.1:5000->5000/tcp    kind-registry
```

You now have a fully working Kubernetes cluster setup on your local system running in Docker. The local registry is also running on port 5000.