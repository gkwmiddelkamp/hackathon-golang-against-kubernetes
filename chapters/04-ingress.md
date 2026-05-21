
# Ingress explained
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
## Using an Ingress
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

## using Gateway API with HTTPRoute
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
