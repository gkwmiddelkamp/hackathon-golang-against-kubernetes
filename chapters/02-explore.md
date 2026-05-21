
# Explore Kubernetes
Explore the local Kubernetes cluster and see what has been set up by default.

## Config
Check your selected config context to make sure the context `kind-hackathon-test` has been selected.
```bash
kubectl config get-contexts
```
```terminaloutput
CURRENT   NAME                                          CLUSTER              AUTHINFO                   NAMESPACE   
*         kind-hackathon-test                            kind-hackathon-test   kind-hackathon-test   
```

## Cluster information
Check your Kubernetes API endpoint
```bash
kubectl cluster-info
```

## Node information
You can get more node information by running this command:
```bash
kubectl get nodes -o wide
```
```terminaloutput
NAME                          STATUS   ROLES           AGE   VERSION   INTERNAL-IP   EXTERNAL-IP   OS-IMAGE                         KERNEL-VERSION    CONTAINER-RUNTIME
hackathon-test-control-plane   Ready    control-plane   16h   v1.35.0   172.18.0.3    <none>        Debian GNU/Linux 12 (bookworm)   6.11.0-1027-oem   containerd://2.2.0
hackathon-test-worker          Ready    <none>          16h   v1.35.0   172.18.0.2    <none>        Debian GNU/Linux 12 (bookworm)   6.11.0-1027-oem   containerd://2.2.0
hackathon-test-worker2         Ready    <none>          16h   v1.35.0   172.18.0.4    <none>        Debian GNU/Linux 12 (bookworm)   6.11.0-1027-oem   containerd://2.2.0
```
The IP addresses in this list should alse be pingable as the docker network in ran locally.
```bash
ping -c3 172.18.0.3
```

To see all the information about a node, run the describe command on a single node.
```bash
kubectl describe node hackathon-test-control-plane
```
This will output the details of a node in a more readable format.
Getting the YAML can be done on all objects in Kubernetes by getting the object and appending the `-o yaml` parameter to the command.
```bash
kubectl get node hackathon-test-control-plane -o yaml
```

## Namespaces
In any empty cluster there will be a few default namespaces. Check them out by running the `get namespaces` command using `kubectl`.
```bash
kubectl get namespaces
```

To see all `default CRD` resources in a namespace, use this command.
```bash
kubectl get all -n kube-system
```
Note that this will only print all `default CRD` resources, any custom CRD's are not printed. These will always need to be found manually.

To find a specific resource type cluster-wide, you can use the `--all-namespaces` or `-A` parameter to a command. Try to get all pods in the cluster by running this command.
```bash
kubectl get pod -A
```
The output will show a similar output as the text below
```terminaloutput
NAMESPACE            NAME                                                  READY   STATUS    RESTARTS      AGE
kube-system          coredns-7d764666f9-hjd29                              1/1     Running   2 (32m ago)   16h
kube-system          coredns-7d764666f9-stj9x                              1/1     Running   2 (32m ago)   16h
kube-system          etcd-hackathon-test-control-plane                      1/1     Running   2 (32m ago)   16h
kube-system          kindnet-9kbnp                                         1/1     Running   2 (32m ago)   16h
kube-system          kindnet-nvh58                                         1/1     Running   2 (32m ago)   16h
kube-system          kindnet-wlpff                                         1/1     Running   2 (32m ago)   16h
kube-system          kube-apiserver-hackathon-test-control-plane            1/1     Running   2 (32m ago)   16h
kube-system          kube-controller-manager-hackathon-test-control-plane   1/1     Running   2 (32m ago)   16h
kube-system          kube-proxy-2mzgq                                      1/1     Running   2 (32m ago)   16h
kube-system          kube-proxy-96b2c                                      1/1     Running   2 (32m ago)   16h
kube-system          kube-proxy-cgm4b                                      1/1     Running   2 (32m ago)   16h
kube-system          kube-scheduler-hackathon-test-control-plane            1/1     Running   2 (32m ago)   16h
local-path-storage   local-path-provisioner-67b8995b4b-dc28w               1/1     Running   2 (32m ago)   16h
```

Note the first column is the namespace where the resource lives. When getting the resources in a specific namespace, this column in omitted.

## Pods
The applications in a Kubernetes Cluster always run in Pods, which have 1 or more containers.
We already got a list of all pods, but we want more information. Using the `-o wide` parameter, we usually can get more information back. For pods, this will show the `Pod IP` and placement.
To get this information of all pods in the namespace `kube-system`, we run the following command. The `-n kube-system` selects the namespace.
```bash
kubectl get pod -n kube-system -o wide
```

```terminaloutput
NAME                                                  READY   STATUS    RESTARTS      AGE   IP           NODE                          NOMINATED NODE   READINESS GATES
coredns-7d764666f9-hjd29                              1/1     Running   2 (36m ago)   17h   10.244.0.3   hackathon-test-control-plane   <none>           <none>
coredns-7d764666f9-stj9x                              1/1     Running   2 (36m ago)   17h   10.244.0.2   hackathon-test-control-plane   <none>           <none>
etcd-hackathon-test-control-plane                      1/1     Running   2 (36m ago)   17h   172.18.0.3   hackathon-test-control-plane   <none>           <none>
kindnet-9kbnp                                         1/1     Running   2 (36m ago)   17h   172.18.0.3   hackathon-test-control-plane   <none>           <none>
kindnet-nvh58                                         1/1     Running   2 (36m ago)   17h   172.18.0.4   hackathon-test-worker2         <none>           <none>
kindnet-wlpff                                         1/1     Running   2 (36m ago)   17h   172.18.0.2   hackathon-test-worker          <none>           <none>
kube-apiserver-hackathon-test-control-plane            1/1     Running   2 (36m ago)   17h   172.18.0.3   hackathon-test-control-plane   <none>           <none>
kube-controller-manager-hackathon-test-control-plane   1/1     Running   2 (36m ago)   17h   172.18.0.3   hackathon-test-control-plane   <none>           <none>
kube-proxy-2mzgq                                      1/1     Running   2 (36m ago)   17h   172.18.0.4   hackathon-test-worker2         <none>           <none>
kube-proxy-96b2c                                      1/1     Running   2 (36m ago)   17h   172.18.0.3   hackathon-test-control-plane   <none>           <none>
kube-proxy-cgm4b                                      1/1     Running   2 (36m ago)   17h   172.18.0.2   hackathon-test-worker          <none>           <none>
kube-scheduler-hackathon-test-control-plane            1/1     Running   2 (36m ago)   17h   172.18.0.3   hackathon-test-control-plane   <none>           <none>
```

To get even more detailed information about a specific pod, we should run the `describe` command or the `-o yaml` parameter.
> 👉 **Action:**
> Try to get all information about the `etcd` pod in the `kube-system` namespace.

```bash
kubectl -n kube-system get pod etcd.... -o yaml
kubectl -n kube-system describe pod etcd...
```

Some of these pods are so-called static pods, the names are always appended with the node name and are usually only used for system purposes. These are not editable via the APi, as these are YAML files on the nodes themselves.
When a pod has a hash in the name like the `coredns` or `kube-proxy` pods, these come via a `Deployment`, `ReplicaSet`, `DaemonSet` or `StatefulSet`.

> 👉 **Action:** Check out the different kind of pods and figure out where they come from using the `ownerReferences` in the YAML output.

### Logs
Applications usually have logs, to view the logs of a pod, run the `kubectl logs <podname>` command. This can use the `-f` parameter to follow the log or `--tail=50` to start with only the last 50 lines of logging of this pod.
Try to get the logging of the api-server pod in the `kube-system` namespace.

## Deployments, ReplicaSets, DaemonSets, and StatefulSets
Look up all already existing resources of these kinds.

## Services
Look up the default services

## ConfigMaps, Secrets
All existing `ConfigMap` and `Secret` resources in the current setup are cluster and system resources, look them up also.
