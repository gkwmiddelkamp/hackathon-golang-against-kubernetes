
# Run your own deployment
In this chapter you will run your own deployments. This will be done using a declarative and imperative way.
Imperative means you tell the system exactly what action to perform. For example, “create this deployment now” using a command like kubectl create deployment ....
Declarative means you describe the desired end state in files, for example, YAML manifests, and Kubernetes figures out how to make the cluster match that state. In practice, declarative is preferred for repeatable, version-controlled environments

In **GitOps** environments, the declarative approach is the standard way to manage infrastructure and applications: you store the desired state of your cluster as YAML manifests, Helm charts, or Kustomize overlays in Git. Tools like **Argo CD** or **Flux** continuously compare the live Kubernetes cluster against what is defined in Git and automatically detect, report, or fix drift.
This makes Git the source of truth: changes are reviewed through pull requests, versioned, auditable, and easy to roll back. Instead of manually running imperative commands against the cluster, you update the desired state in Git and let the GitOps controller reconcile the cluster to match it.

In the practices below we will have a local source of truth by using static YAMLs.

## Imperative deployments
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

### Exposing the application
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

### Scaling
The strength of Kubernetes is scaling applications. We will scale the deployment to 4 replicas.

```bash
kubectl scale deployment/nginx --replicas=4
```
> 👉 **Action:**
> Check out the `get pod` output and wait until the four replicas are Running.
>
> When they are running, open the logging to the deployment again and refresh the web browser a few times.

The logging should appear only once every four refreshes as Kubernetes does a Round Robin load balancing by default.
It is possible to get the logging of all four pods using the logs command. We filter the logging based on pod labels.

```bash
kubectl logs -f -l app=nginx
```

### CLI access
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

### Restarting deployments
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
watch -n 1 kubectl get pods
```


## Declarative deployments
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
If it does not contain this, use the `-n namespace-name` when executing the `apply` command. After applying a manifest, the namespace will always show in the metadata of the created resource.

The nginx application should be reachable on NodePort `32000`. Test it in a browser.

### Update the running configuration
> 👉 **Action:**
> Alter the YAML file to change these configurations and re-apply the YAML to apply them to the cluster.
> - Change the user ID the container runs as to `10010`
> - Change the NodePort to `32050`
> - Change the image tag from latest to version `1.31-alpine`
>
> Apply the altered manifest and check the output. Some lines will say `unchanged`, while others show `configured`.
> 
> Check out the altered applied configuration in the cluster by inspecting the pods. The NodePort 32000 should also not be responsive anymore as it has been changed.
