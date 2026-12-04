# Hackathon Golang against Kubernetes

![Project logo](assets/images/pgakc-logo.png)

> ⚠️ **Note on versions:** This manual was written at a specific point in time and
> may be outdated. The versions of the tools and packages referenced here
> (Kind, Kubebuilder, kubectl, Go, container images, …) may no longer be the
> latest, and newer versions may be needed or behave slightly differently. If a
> step does not work as described, check for newer releases of the involved
> tools before digging deeper.

## What is this hackathon?

**Golang against Kubernetes** is a hands-on, step-by-step hackathon guide about
working with Kubernetes using Go. Everything runs locally on your own machine:
a Kubernetes cluster inside Docker (via [Kind](https://kind.sigs.k8s.io/)), a
local container registry, real deployments, and finally a Kubernetes
controller written in Go with
[Kubebuilder](https://book.kubebuilder.io/) and
[Tilt](https://docs.tilt.dev/).

No cloud account, no production cluster, and no destructive steps: at the end
of the guide you tear everything down again.

_A hackathon by [Gijs Middelkamp](https://github.com/gkwmiddelkamp)._

## What will you learn?

By following this guide you will:

- **Set up a local Kubernetes cluster** in Docker with Kind, including a local
  container registry for building and serving your own images.
- **Become fluent with `kubectl`**: inspect nodes, namespaces, pods, services,
  ConfigMaps and Secrets, read logs, port-forward, and exec into running
  containers.
- **Deploy applications imperatively and declaratively**: create Deployments,
  expose them with Services, scale them, do rolling restarts, and edit
  declarative YAML manifests with security contexts, resource limits and
  NetworkPolicies.
- **Understand how traffic reaches services in a cluster**: the difference
  between NodePort, Ingress and the Gateway API (`HTTPRoute`), and why
  production clusters route through a single controlled entry point.
- **Build a Kubernetes controller-manager in Go** with Kubebuilder: write
  reconcilers that watch resources, force re-reconciles, and update resource
  status and conditions.
- **Define and use a Custom Resource Definition (CRD)**: create an
  `Employee` resource whose controller automatically creates a Deployment for
  every employee.
- **Develop a Kubernetes operator in a local dev loop** with Tilt: change
  code, rebuild, and redeploy automatically through the local registry.
- **Clean up properly**: remove the cluster and all Docker resources so your
  machine is left in a clean state.

## Prerequisites

You will need the following tools, all installed and working:

| Tool | Purpose |
| ---- | ------- |
| [Docker](https://docs.docker.com/engine/install/) | Runs the local cluster |
| [Kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installing-from-release-binaries) | Kubernetes-in-Docker cluster |
| [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/) | Interact with the cluster |
| [Tilt](https://docs.tilt.dev/install.html) | Local dev loop for the controller |
| [Kubebuilder](https://book.kubebuilder.io/quick-start) | Scaffold the Go project |
| Go > 1.23 | Language runtime |

## Chapters

1. [Prerequisites](chapters/01-prepare.md)  
   Prepare your local environment and install the required tools.

2. [Explore Kubernetes](chapters/02-explore.md)  
   Explore the local Kubernetes cluster and inspect default resources.

3. [Run your own deployment](chapters/03-run-your-own.md)  
   Deploy applications imperatively and declaratively using Kubernetes manifests.

4. [Ingress explained](chapters/04-ingress.md)  
   Learn how Ingress, Gateway, and HTTPRoute expose services inside the cluster.

5. [Building our own application](chapters/05-build-your-own.md)  
   Build a Kubernetes controller-manager application with Kubebuilder and Go.

6. [Use of CRDs](chapters/06-crd.md)  
   Work with Custom Resource Definitions and extend Kubernetes behavior.

7. [Cleanup](chapters/07-cleanup.md)  
   Remove the local Kubernetes cluster and related Docker resources.

## Repository layout

```
├── chapters/   # The step-by-step guide, in order
├── assets/     # Manifests, Tilt config, example code and images
├── hack/       # Scripts, e.g. the Kind cluster installer
└── README.md
```
