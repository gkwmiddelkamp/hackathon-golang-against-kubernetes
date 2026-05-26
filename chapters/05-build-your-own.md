
# Building our own application
In the next chapter, we will use **Kubebuilder** to create a new Kubernetes controller-manager project. This project will contain a controller that talks to the Kubernetes API, watches resources, and reconciles the actual cluster state with the desired state.

We will also define our own **Custom Resource Definitions**, or **CRDs**, which extend Kubernetes with new resource types specific to our application or platform. These custom resources can then be managed with `kubectl` just like built-in Kubernetes objects, while our controller-manager contains the logic that reacts to them.

## Initiate a new project
Navigate to the created folder for this hackathon and run the following command to create a new project.

```bash
kubebuilder init --domain hackathon.previder.io --repo hackathon.previder.io/myoperator --multigroup=true
```

This scaffolds a full project including `cmd/main.go`, `Dockerfile`, `Makefile` and other necessary files.
When built, this controller manager will have metrics, leader election, health checks, and the possibility to communicate with Kubernetes.

> 👉 **Action:**
> inspect the created files and folder, opening this folder in an editor is now possible

## Copy custom scripts
In this example we will use `tilt` to run and debug our code and running container. For this we will need to copy the following files and directories from the `assets` directory to the hackathon project directory.

```bash
cp -r assets/controller-manager/tilt-deployments ~/git/hackathon
cp assets/controller-manager/Tiltfile ~/git/hackathon/Tiltfile
```

Now we can start Tilt in the project directory to start the compilation and running of the code. It will create a `Deployment`, `ServiceAccount`, `ClusterRole` and `ClusterRoleBinding` for this session.
The image tag in the deployment will be replaced by a tilt-managed one which will use the local registry we set up before.

## Start Tilt
Run a separate terminal to start and keep Tilt running.
```bash
make install
make deploy
tilt up
```

Open a browser to http://localhost:10350 and see the progress of the build.
The tab `my-controller-manager` is the build and runtime of our code, open this.

This application is now an empty shell running with no real purpose. The next step will give exactly this to it.

## Reconciler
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

### Pod status display
In the `internal/controller/core/pod_controller.go` file, find the following line:
```text
// TODO(user): your logic here
```
Replace the comment with the following code. For a breakdown of the code, check the [assets/code/go-function.md](../assets/code/go-function.md) file.
```go
pod := &corev1.Pod{}
if err := r.Get(ctx, req.NamespacedName, pod); err != nil {
  log.Println(err, "unable to fetch Pod")
  return ctrl.Result{}, client.IgnoreNotFound(err)
}

log.Println("Found pod", "name", pod.Name, "phase", pod.Status.Phase, "ip address", pod.Status.PodIP)
```
After saving the file, the tab in Tilt should automatically pick up the change and start building.
If your IDE does not automatically add it, add the import `log`.

When the build and upload to the local registry are done, check the logging for the pod status.

Sometimes Tilt does not do things in the right order, try to redeploy or restart tilt if you get errors about unpullable images or service account permissions.

You should be seeing the pod name, state, and ip addresses being reconciled.

### Force reconcile
A forced reconciling can be useful when you want your controller to re-check a resource even though Kubernetes did not receive a normal watch event for it.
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

Required extra imports:
- "strings"
- "time"

## Service status updating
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
