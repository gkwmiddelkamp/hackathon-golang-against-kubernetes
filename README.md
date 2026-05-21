# Hackathon Kubernetes and Golang

## Prerequisites
### Used tools
Make sure you have these tools installed and working:
- [Tilt](https://docs.tilt.dev/install.html)
- [Kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installing-from-release-binaries)
- [Kubebuilder](https://book.kubebuilder.io/quick-start)
- [Kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/)
- [Docker](https://docs.docker.com/engine/install/)
- Golang > 1.23

Make sure the Docker engine is running and your user is in the docker group and the commands all work by getting the version of the tool.

```bash
tilt version
kind version
kubebuilder version
kubectl version
docker version
docker ps
```

Optional:
Install the autocompletion for kubectl with [this manual](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_completion/)

### Documentation
Kubernetes documentation is very complete. Use the documentation to search the commands and specification if needed: [Documentation](https://kubernetes.io/docs/concepts/)

### Environment
Create a new folder outside your editor.

```bash
mkdir -p ~/git/hackathon
```

This folder needs to be empty when we start with our scripts, otherwise some of the next steps will fail.

## Local Kubernetes cluster
Create a local Kubernetes cluster with a local registry.

We will use the script in the hack folder to run a cluster locally on Docker (Kubernetes In Docker)
```bash
hack/kind-install.sh
```
This script will run a config and set up a local registry in Docker.

After this script, when running this command, you should be seeing an active Kubernetes cluster with 3 nodes. 1 control plane and 2 worker nodes.
Kind sets the Kubernetes context automatically, so no config altering is needed.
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
With an output similar to the below:
```terminaloutput
CONTAINER ID   IMAGE                  COMMAND                  CREATED          STATUS          PORTS                       NAMES
acbcb93f0ccf   kindest/node:v1.35.0   "/usr/local/bin/entr…"   30 seconds ago   Up 29 seconds                               hackathon-test-worker2
2726484c8798   kindest/node:v1.35.0   "/usr/local/bin/entr…"   30 seconds ago   Up 29 seconds                               hackathon-test-worker
f5c246bba652   kindest/node:v1.35.0   "/usr/local/bin/entr…"   30 seconds ago   Up 29 seconds   127.0.0.1:34445->6443/tcp   hackathon-test-control-plane
70948ce45d84   registry:2             "/entrypoint.sh /etc…"   6 weeks ago      Up 7 hours      127.0.0.1:5000->5000/tcp    kind-registry
```

You now have a fully working Kubernetes cluster setup on your local system running in Docker.

## Explore Kubernetes
Explore the local Kubernetes cluster and see what has been set up by default.

### Config
Check your selected config context to make sure the context `kind-hackathon-test` has been selected.
```bash
kubectl config get-contexts
```
```terminaloutput
CURRENT   NAME                                          CLUSTER              AUTHINFO                   NAMESPACE   
*         kind-hackathon-test                            kind-hackathon-test   kind-hackathon-test   
```

### Cluster information
Check your Kubernetes API endpoint
```bash
kubectl cluster-info
```

### Node information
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

### Namespaces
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

### Pods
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

#### Logs
Applications usually have logs, to view the logs of a pod, run the `kubectl logs <podname>` command. This can use the `-f` parameter to follow the log or `--tail=50` to start with only the last 50 lines of logging of this pod.
Try to get the logging of the api-server pod in the `kube-system` namespace.

### Deployments, ReplicaSets, DaemonSets, and StatefulSets
Look up all already existing resources of these kinds.

### Services
Look up the default services

### ConfigMaps, Secrets
All existing `ConfigMap` and `Secret` resources in the current setup are cluster and system resources, look them up also.

## Run your own deployment
In this chapter you will run your own deployments. This will be done using a declarative and imperative way.
Imperative means you tell the system exactly what action to perform. For example, “create this deployment now” using a command like kubectl create deployment ....
Declarative means you describe the desired end state in files, for example, YAML manifests, and Kubernetes figures out how to make the cluster match that state. In practice, declarative is preferred for repeatable, version-controlled environments

In **GitOps** environments, the declarative approach is the standard way to manage infrastructure and applications: you store the desired state of your cluster as YAML manifests, Helm charts, or Kustomize overlays in Git. Tools like **Argo CD** or **Flux** continuously compare the live Kubernetes cluster against what is defined in Git and automatically detect, report, or fix drift.
This makes Git the source of truth: changes are reviewed through pull requests, versioned, auditable, and easy to roll back. Instead of manually running imperative commands against the cluster, you update the desired state in Git and let the GitOps controller reconcile the cluster to match it.

In the practices below we will have a local source of truth by using static YAMLs.

### Imperative deployments
For testing clusters, running commands is great for fast testing, this is not best-practice in production environments. 
Create a deployment of Nginx with one replica.

```bash
kubectl create deployment nginx --image=nginx --replicas=1
```
After running this command check the output of the `get pod` command until the nginx replica is running.

To get direct access to the pod port and bypassing any possible `Service`, we can do a `port-forward` into the deployment or even one pod.
Open this in a seperate console tab for some debugging.
```bash
kubectl port-forward deployment/nginx 8080:80
```
> 👉 **Action:** 
> Check your browser at [localhost:8080](http://localhost:8080) to check out your first Kubernetes deployment.
> open the logging to the deployment and refresh to see the logging roll in.
```bash
kubectl logs -f deployment/nginx
```

#### Exposing the application
We now port-forwarded directly into the application, but that's for debugging purposes only.
Using Services we can expose the application the Kubernetes way.
```bash
kubectl expose deployment/nginx --port 80 --type NodePort
```

After running this command, check the output of `get service` and see the new `nginx` service live.

> 👉 **Action:** 
> Check out the YAML of this service to see how it is linked to this application.
> 
> The NodePort type service exposes this application on every node on the port shown.
> Open your webbrowser to one of the node IP's at the port of the `nginx` service.

#### Scaling
The strength of Kubernetes is scaling applications. We will scale the deployment to 4 replicas.

```bash
kubectl scale deployment/nginx --replicas=4
```
> 👉 **Action:**
> Check out the `get pod` output and wait until the four replicas are Running.
> 
> When they are running, open the logging to the deployment again and refresh the webbrowser a few times. 

The logging should appear only once every 4 refreshes as Kubernetes does a Round Robin load balancing by default.
It is possible to get the logging of all 4 pods using the logs command. We filter the logging based on pod labels.

```bash
kubectl logs -f -l app=nginx
```

#### CLI access
Depending on the entrypoint of the image, you can exec into a running container. Run the following command to change the index.html file in the connected pod.
```bash
kubectl exec deployment/nginx -- sed -i 's/nginx!/previder!/g' /usr/share/nginx/html/index.html
```

and refresh the webpage a few times to see the result.
> 👉 **Action:**
> Figure out why not every call shows the new title by inspecting the pods of the deployment
 
To get bash and root access into a specific pod, run this command.
```bash
kubectl exec -ti podname -- bash
```

#### Restarting deployments
Sometimes a deployment needs a restart, you can do this by deleting pod for pod or by executing a full rollover.

> 👉 **Action:**
> use the kubectl delete pod command to delete a single pod and see it automatically come back because the deployment requires 4 replicas.
 
This will remove the pod and then start a new one, which could cause an unwanted outage. To prevent this, execute a proper restart of the deployment.

```bash
kubectl rollout restart deployment nginx
```
This command will first spin up a new pod before deleting the old one. Based on the `Deployment` strategy found in the YAML output it will do a RollingUpdate or a Recreate.

> 👉 **Action:**
> inspect the deployment YAML and change the deployment strategy to Recreate.
 
Restart the deployment again while checking the pods with the following command
```bash
watch -n 2 kubectl get pods
```


### Declarative deployments
The folder `assets/declarative` contains a prepared manifest. 
It contains five YAML manifests including a `Namespace` and `NetworkPolicy` kind. 
This is used to safely run this workload isolated from other workloads 

> 👉 **Action:**
> inspect the file and identify the following configuration points
> - Is the pod running as root?
> - Why are there two replicas running?
> - What are the extra labels on the namespace for?
> - If any of these pods is the victim of an attack and someone gets access to the container, what could they access on the network?
> - What are the usage limits of a single pod? 
> - If the container is compromised, where can the attacker write?

Apply the configuration using the following command
```bash
kubectl apply -f assets/declarative/install.yaml
```
Note that none of the resources are deployed in the `default` namespace like before. The manifest contains a static namespace.
If it does not contain this, use the `-n namespace-name` when executing the `apply` command.

The nginx application should be reachable on NodePort `32000`. Test it in a browser.

#### Update the running configuration
Alter the YAML file to change these configurations and re-apply the YAML to apply them to the cluster.
* Change the user ID the container runs as to `10010`
* Change the NodePort to `32050`
* Change the image tag from latest to version `1.31-alpine`

Apply the altered manifest and check the output. Some lines will say `unchanged`, while others show `configured`.

Check out the altered applied configuration in the cluster by inspecting the pods. The NodePort 32000 should also not be responsive anymore as it has been changed.

### Ingress explained
***This is an informational chapter.***

In the earlier practice, a `NodePort` exposes the application directly on every Kubernetes node using a high port, for example `http://node-ip:31234`. That is useful for local testing, but in production you usually want one controlled entry point into the cluster, handled by an **Ingress Controller** or a **Gateway API implementation**.
With these approaches, your application usually stays behind a normal internal `Service`, and external traffic is routed based on hostnames and paths.
Example internal `Service`:
```yaml
apiVersion: v1
kind: Service
metadata:
  name: nginx
  namespace: nginx-daemonset
spec:
  type: ClusterIP
  selector:
    app: nginx
  ports:
    - name: http
      port: 80
      targetPort: 8080
```
The service is now only reachable inside the cluster. External access is handled separately.
#### Using an Ingress
An Ingress describes HTTP routing rules. It says: when traffic comes in for a specific hostname and path, send it to this Kubernetes Service.
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: nginx
  namespace: nginx-daemonset
spec:
  ingressClassName: nginx
  rules:
    - host: nginx.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: nginx
                port:
                  number: 80
```
In this example:
* nginx.example.com is the public hostname.
* / means all paths under that hostname.
* Traffic is forwarded to the nginx Service.
* The Service forwards traffic to the nginx pods.
* ingressClassName: nginx tells Kubernetes which ingress controller should handle this rule.

So instead of visiting `http://node-ip:31234` you would visit `http://nginx.example.com`.

### using Gateway API with HTTPRoute
[Gateway API](https://gateway-api.sigs.k8s.io/docs/introduction/) is a newer and more expressive way to configure traffic routing. Instead of using only an Ingress, you define routing with resources like HTTPRoute.
An HTTPRoute connects HTTP routing rules to a Gateway.
```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: nginx
  namespace: nginx-daemonset
spec:
  parentRefs:
    - name: public-gateway
      namespace: gateway-system
  hostnames:
    - nginx.example.com
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /
      backendRefs:
        - name: nginx
          port: 80
```

In this example:
* parentRefs points to the existing Gateway that receives external traffic.
* hostnames defines the hostname this route handles.
* The route matches requests to /.
* Traffic is forwarded to the nginx Service on port 80.

The traffic flow looks like this:
```text
User
  -> nginx.example.com
  -> Ingress Controller or Gateway
  -> Kubernetes Service
  -> Nginx Pod
```

The main idea is that in production you usually avoid exposing every application directly with `NodePort`. Instead, you expose a controlled entry point into the cluster and use `Ingress` or `HTTPRoute` rules to route traffic to the correct internal services.

## Building our own application
In the next chapter, we will use **Kubebuilder** to create a new Kubernetes controller-manager project. This project will contain a controller that talks to the Kubernetes API, watches resources, and reconciles the actual cluster state with the desired state.

We will also define our own **Custom Resource Definitions**, or **CRDs**, which extend Kubernetes with new resource types specific to our application or platform. These custom resources can then be managed with `kubectl` just like built-in Kubernetes objects, while our controller-manager contains the logic that reacts to them.

### Initiate a new project
Navigate to the created folder for this exercise and run the following command to create a new project.

```bash
kubebuilder init --domain hackathon.previder.io --repo hackathon.previder.io/myoperator --multigroup=true
```

This scaffolds a full project including `cmd/main.go`, `Dockerfile`, `Makefile` and other necessary files.
When built, this controller manager will have metrics, leader election, health checks, and the possibility to communicate with Kubernetes.

> 👉 **Action:**
> inspect the created files and folder, opening this folder in an editor is now possible

### Copy custom scripts
In this example we will use `tilt` to run and debug our code and running container. For this we will need to copy the following files and directories from the `assets` directory to the hackathon project directory.

```bash
cp -r assets/controller-manager/tilt-deployments ~/git/hackathon
cp assets/controller-manager/Tiltfile ~/git/hackathon/Tiltfile
```

Now we can start Tilt in the project directory to start the compilation and running of the code. It will create a `Deployment`, `ServiceAccount`, `ClusterRole` and `ClusterRoleBinding` for this session.
The image tag in the deployment will be replaced by a tilt-managed one which will use the local registry we set up before.

### Start Tilt
Run a separate terminal to start and keep Tilt running.
```bash
make install
make deploy
tilt up
```

Open a browser to http://localhost:10350 and see the progress of the build. 
The tab `my-controller-manager` is the build and runtime of our code, open this.

This application is now an empty shell running with no real purpose. The next step will give exactly this to it.

### Reconciler
A **Kubernetes reconciler** is the core loop of a controller: it watches resources, compares the **desired state** described in Kubernetes objects with the **actual state** in the cluster, and makes changes until they match. For example, if a custom resource says an application should exist, the reconciler may create or update Deployments, Services, or other resources to reach that desired state.

When reconciliation fails, Kubernetes controllers usually **retry** the request so temporary problems, such as API conflicts or unavailable dependencies, can recover automatically. These retries often use **exponential backoff**, meaning the controller waits a short time after the first failure, then progressively longer after repeated failures, preventing the controller from overwhelming the Kubernetes API or continuously failing in a tight loop.

We will create two reconsilers, one for the `pod` and one for the `service` resource. These will be recolsilers to read or update existing resources.

After running these commands we will have extra controllers in the `internal/controller` directory and all the permissions will be handled.
```bash
kubebuilder create api --group core --version v1 --kind Pod --resource=false --controller=true
kubebuilder create api --group core --version v1 --kind Service --resource=false --controller=true
```

* --resource=false — skips generating a new CRD (Pod/Service already exist)
* --controller=true — generates the controller/reconciler stub

Run these commands again to update the RBAC for the controller
```bash
make manifests
make deploy
```

> 👉 **Action:**
> inspect the created files and cmd/main.go for the changes.

#### Pod status display
In the `internal/controller/core/pod_controller.go` file, find the following line:
```text
// TODO(user): your logic here
```
Replace the comment with the following code. For a breakdown of the code, check the [assets/code/go-function.md](assets/code/go-function.md) file.
```go
pod := &corev1.Pod{}
if err := r.Get(ctx, req.NamespacedName, pod); err != nil {
  log.Println(err, "unable to fetch Pod")
  return ctrl.Result{}, client.IgnoreNotFound(err)
}

log.Println("Found pod", "name", pod.Name, "phase", pod.Status.Phase, "ip address", pod.Status.PodIP)
```
After saving the file, the tab in Tilt should automatically pick up the change and start building.

When the build and upload to the local registry are done, check the logging for the pod status.

You should be seeing the pod name, state, and ip addresses being reconciled.

#### Force reconcile
A forced reconcile can be useful when you want your controller to re-check a resource even though Kubernetes did not receive a normal watch event for it.
It is also useful when the controller depends on external systems that Kubernetes does not automatically watch, such as cloud APIs, DNS providers, databases, or other services. If the external state changed outside Kubernetes, a forced reconcile lets the controller compare the current external state with the desired state again and repair any drift.
Common cases include:
* Retrying after a temporary failure
* Recovering from external drift
* Debugging reconciler logic
* Recreating missing child resources
* Re-checking status conditions
* Handling events that Kubernetes itself does not know about

A reconcile can always be triggered by adding an annotation or changing a resource any other way.

Now add the following line between the `log.Println` and `return` line to add some logic.
This will force a reconcile after 3 seconds for all `coredns` pods.
```go
if strings.HasPrefix(pod.Name, "coredns") {
  return ctrl.Result{RequeueAfter: time.Second * 3}, nil
}
```

### Service status updating
Some useful and common things to update are the `Status` and `Conditions` of resources.
In this chapter you will update the service named `nginx`

In the `internal/controller/core/service_controller.go`, update the `Reconcile func` with the following code.

```go
service := &corev1.Service{}
if err := r.Get(ctx, req.NamespacedName, service); err != nil {
    return ctrl.Result{}, client.IgnoreNotFound(err)
}

if service.Name == "nginx" {
    meta.SetStatusCondition(&service.Status.Conditions, metav1.Condition{
        Type:    "HackathonSuccessful",
        Status:  metav1.ConditionTrue,
        Reason:  "ServiceMatched",
        Message: "Service nginx was reconciled successfully",
    })

    if err := r.Status().Update(ctx, service); err != nil {
        return ctrl.Result{}, err
    }
    log.Println("Service updated successfully", service.Name)
}
```

Add the following import at the top of the file:
```go
metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
```

After the code has been rebuilt and a reconcile has run, check out the nginx service using this command
```bash
kubectl get svc nginx -o yaml
```

This should now be containing the status condition `HackathonSuccessful` as `True`.

### Custom CRD

```bash
kubebuilder create api --group custom --version v1alpha1 --kind Employee
```
Choose `y` for both the options `Create Resource` and `Create Controller` and wait until the scaffolding is done.

Now we need to create the CRD manifest for the new `Employee` kind. After every change to the object v1alpha1/Employee we need to run this command.
```bash
# Run first time
make deploy
# Run after first time on every change to the CRD object
make generate
make install
```

> 👉 **Action:**
> inspect the created files in api/custom/v1alpha1 and cmd/main.go for the changes

Add these fields directly above the `Employee struct`, under the line containing
```terminaloutput
// +kubebuilder:subresource:status
```
```go
// +kubebuilder:printcolumn:name="First Name",type=string,JSONPath=`.spec.firstName`
// +kubebuilder:printcolumn:name="Last Name",type=string,JSONPath=`.spec.lastName`
// +kubebuilder:printcolumn:name="Department",type=string,JSONPath=`.spec.department`,priority=1
// +kubebuilder:printcolumn:name="Important",type=boolean,JSONPath=`.spec.important`,priority=1
```

Find the `Foo` field in the `EmployeeSpec struct` and replace it with these fields
```go
// firstName is obvious what it contains
// +optional
FirstName string `json:"firstName,omitempty"`
// lastName is obvious what it contains
// +optional
LastName string `json:"lastName,omitempty"`
// department is obvious what it contains
// +optional
Department string `json:"department,omitempty"`
// important is obvious what it contains
Important  bool    `json:"important,omitempty"`
```

After running the `make` commands to create the DeepCopy and CRD in the cluster, the controller-manager should start and kubectl should have the `employee.custom.hackathon.previder.io` kind available.

```bash
kubectl get crd
```

To create an employee, apply the manifest from `assets/employee/manifest.yaml` to the cluster.

> 👉 **Action:**
> run kubect get employee and the -o wide version to see your result

### Use of CRDs
A CRD can just be a administrative resource, or have some action depending on it.
We will make sure that for every employee there will be a deployment spun up for that employee.
For important employees, you will get two replicas instead of just the one.

Copy the contents of `assets/employee/employee_controller.go` to the controller manager employee controller code.
Look through the code and see what it does.

After the copy, run this command to create the DeepCopy and apply the new RBAC to the cluster
```bash
make generate
make deploy
```

> 👉 **Action:**
> Create a few employees and make some important to see the difference in deployment.
> Try to alter the CRD and code so you can give an image to an employee to run, this can be either just a version of NGinx or an entirely different image.

## Cleanup
To clean up after yourself, shut down tilt and run these commands
```bash
kind delete clusters hackathon-test
docker rm -f kind-registry
```