# Learning k8s probes

I've created a simple app that will be deployed to k8s and will have liveness, readiness and startup probes.

In the `/app` folder you can find the source code of the app with Dockerfile. 
In the `/manifests` folder you can find the deployment manifest with commented images to test different scenarios. There are next images:
- undergroundculture/go-crud-with-probes:1.0 - default image with liveness, readiness probes that work fine.
- undergroundculture/go-crud-with-probes:ready-fail - readiness probe will fail
- undergroundculture/go-crud-with-probes:live-fail - liveness probe will fail
- undergroundculture/go-crud-with-probes:live-ready-fail - liveness and readiness probes will fail
- undergroundculture/go-crud-with-probes:startup - there is a startup probe and application takes 15 seconds to start
- undergroundculture/go-crud-with-probes:startup-fail - startup probe will fail because application takes 15 seconds to start (make sure manifests/deployment.yaml has startupProbe and params are correct)

Here we will cover only fails of liveness/readiness probes and success of startup probe.
At the start of each scenario assume we already have deploy with image undergroundculture/go-crud-with-probes:1.0.

```bash
~: kubectl describe deploy/go-crud-with-probes | grep -i image
   Image:      undergroundculture/go-crud-with-probes:1.0
```

And we have 3 replicas of this deployment:

Readiness and liveness probes params in manifests/deployment.yaml are equal.

```bash
~: kubectl get pods
NAME                                  READY   STATUS    RESTARTS      AGE
go-crud-with-probes-8b94f5494-2fvpn   1/1     Running   0             17m
go-crud-with-probes-8b94f5494-cfck2   1/1     Running   0             17m
go-crud-with-probes-8b94f5494-z85w9   1/1     Running   0             17m
```

---
### readiness probe only fail

If readiness probe will fail therefore deployment's service will not have endpoint to such pod. Suppose we have such service (take a look at endpoints):

```bash
~: kubectl describe svc/go-crud-with-probes
Name:                     go-crud-with-probes
Namespace:                observability
Labels:                   app=go-crud-with-probes
Annotations:              <none>
Selector:                 app=go-crud-with-probes
Type:                     ClusterIP
IP Family Policy:         SingleStack
IP Families:              IPv4
IP:                       10.110.112.35
IPs:                      10.110.112.35
Port:                     http  8080/TCP
TargetPort:               8080/TCP
Endpoints:                10.244.4.55:8080,10.244.2.54:8080,10.244.1.67:8080
Session Affinity:         None
Internal Traffic Policy:  Cluster
Events:                   <none>
```

In this scenario i deployed new pod with image undergroundculture/go-crud-with-probes:ready-fail and after that i checked that service still has endpoints. The new pod will not be in ready state and will be killed by kubelet (and `restartPolicy` will come into play). But take a look how service's endpoint will change:

```bash
~: kubectl get endpoints go-crud-with-probes -w
Warning: v1 Endpoints is deprecated in v1.33+; use discovery.k8s.io/v1 EndpointSlice
NAME                  ENDPOINTS                                            AGE
go-crud-with-probes   10.244.1.67:8080,10.244.2.54:8080,10.244.4.55:8080   99s
go-crud-with-probes   10.244.2.54:8080,10.244.4.55:8080                    117s
go-crud-with-probes   10.244.2.54:8080,10.244.4.55:8080                    118s
go-crud-with-probes   10.244.2.54:8080,10.244.4.55:8080                    118s
```

We will have only 2 endpoints for our deployment since our readiness probe will fail and traffic will not be routed to this pod.

---
### liveness probe only fail

If liveness probe will fail the kubelet will restart the pod.

```bash
~: kubectl get pods
NAME                                   READY   STATUS    RESTARTS      AGE
go-crud-with-probes-5b85cc55cd-ppxl8   0/1     Running   1 (7s ago)    47s
go-crud-with-probes-5b85cc55cd-rpfkt   0/1     Running   1 (1s ago)    31s
go-crud-with-probes-5b85cc55cd-x5pr7   1/1     Running   1 (16s ago)   47s
grafana-dc68c9898-8xkbh                1/1     Running   0             29h
~: kubectl get pods
NAME                                   READY   STATUS    RESTARTS      AGE
go-crud-with-probes-5b85cc55cd-ppxl8   0/1     Running   1 (11s ago)   51s
go-crud-with-probes-5b85cc55cd-rpfkt   0/1     Running   1 (5s ago)    35s
go-crud-with-probes-5b85cc55cd-x5pr7   1/1     Running   1 (20s ago)   51s
grafana-dc68c9898-8xkbh                1/1     Running   0             29h
~: kubectl get pods
NAME                                   READY   STATUS    RESTARTS      AGE
go-crud-with-probes-5b85cc55cd-ppxl8   1/1     Running   1 (23s ago)   63s
go-crud-with-probes-5b85cc55cd-rpfkt   1/1     Running   1 (17s ago)   47s
go-crud-with-probes-5b85cc55cd-x5pr7   0/1     Running   2 (2s ago)    63s
grafana-dc68c9898-8xkbh                1/1     Running   0             29h
```

But the service will have 3 endpoints:

```bash
~: kubectl describe svc/go-crud-with-probes
Name:                     go-crud-with-probes
Namespace:                observability
Labels:                   app=go-crud-with-probes
Annotations:              <none>
Selector:                 app=go-crud-with-probes
Type:                     ClusterIP
IP Family Policy:         SingleStack
IP Families:              IPv4
IP:                       10.110.112.35
IPs:                      10.110.112.35
Port:                     http  8080/TCP
TargetPort:               8080/TCP
Endpoints:                10.244.4.55:8080,10.244.2.54:8080,10.244.1.68:8080
Session Affinity:         None
Internal Traffic Policy:  Cluster
Events:                   <none>
~: kubectl get endpoints go-crud-with-probes -w
Warning: v1 Endpoints is deprecated in v1.33+; use discovery.k8s.io/v1 EndpointSlice
NAME                  ENDPOINTS                                            AGE
go-crud-with-probes   10.244.1.68:8080,10.244.2.54:8080,10.244.4.55:8080   2m56s
go-crud-with-probes   10.244.1.68:8080,10.244.2.54:8080                    2m58s
go-crud-with-probes   10.244.1.68:8080,10.244.2.54:8080                    2m59s
go-crud-with-probes   10.244.1.68:8080,10.244.2.54:8080                    2m59s
go-crud-with-probes   10.244.1.68:8080,10.244.2.54:8080,10.244.2.57:8080   3m9s
go-crud-with-probes   10.244.1.68:8080,10.244.2.57:8080                    3m9s
go-crud-with-probes   10.244.1.68:8080,10.244.2.57:8080,10.244.4.58:8080   3m10s
go-crud-with-probes   10.244.2.57:8080,10.244.4.58:8080                    3m10s
go-crud-with-probes   10.244.2.57:8080,10.244.4.58:8080                    3m11s
go-crud-with-probes   10.244.1.69:8080,10.244.2.57:8080,10.244.4.58:8080   3m21s
```

---
### liveness and readiness probes fail

In this scenario we will have 3 pods with image undergroundculture/go-crud-with-probes:live-ready-fail.

The interesting thing is that the container will not be ready to accept traffic because readiness probe will fail.
But the container will be restarted by kubelet *since we have equal liveness and readiness probes params*.

```bash
~: kubectl get pods
NAME                                   READY   STATUS    RESTARTS   AGE
go-crud-with-probes-7ff59cc9bd-x7mkm   0/1     Running   0          11s
go-crud-with-probes-7ff59cc9bd-xvnnq   0/1     Running   0          11s
go-crud-with-probes-8b94f5494-27czg    1/1     Running   0          33s
go-crud-with-probes-8b94f5494-nrwhs    1/1     Running   0          33s
grafana-dc68c9898-8xkbh                1/1     Running   0          29h
~: kubectl get pods
NAME                                   READY   STATUS    RESTARTS     AGE
go-crud-with-probes-7ff59cc9bd-x7mkm   0/1     Running   1 (5s ago)   45s
go-crud-with-probes-7ff59cc9bd-xvnnq   0/1     Running   1 (5s ago)   45s
go-crud-with-probes-8b94f5494-27czg    1/1     Running   0            67s
go-crud-with-probes-8b94f5494-nrwhs    1/1     Running   0            67s
grafana-dc68c9898-8xkbh                1/1     Running   0            29h
~: kubectl get pods
NAME                                   READY   STATUS    RESTARTS     AGE
go-crud-with-probes-7ff59cc9bd-x7mkm   0/1     Running   3 (9s ago)   109s
go-crud-with-probes-7ff59cc9bd-xvnnq   0/1     Running   3 (9s ago)   109s
go-crud-with-probes-8b94f5494-27czg    1/1     Running   0            2m11s
go-crud-with-probes-8b94f5494-nrwhs    1/1     Running   0            2m11s
grafana-dc68c9898-8xkbh                1/1     Running   0            29h
~: kubectl get pods
NAME                                   READY   STATUS             RESTARTS     AGE
go-crud-with-probes-7ff59cc9bd-x7mkm   0/1     CrashLoopBackOff   4 (6s ago)   2m46s
go-crud-with-probes-7ff59cc9bd-xvnnq   0/1     CrashLoopBackOff   4 (6s ago)   2m46s
go-crud-with-probes-8b94f5494-27czg    1/1     Running            0            3m8s
go-crud-with-probes-8b94f5494-nrwhs    1/1     Running            0            3m8s
grafana-dc68c9898-8xkbh                1/1     Running            0            29h
```


Take a not that service will have only 2 endpoints after deploying new version.

```bash
~: kubectl describe svc/go-crud-with-probes
Name:                     go-crud-with-probes
Namespace:                observability
Labels:                   app=go-crud-with-probes
Annotations:              <none>
Selector:                 app=go-crud-with-probes
Type:                     ClusterIP
IP Family Policy:         SingleStack
IP Families:              IPv4
IP:                       10.110.112.35
IPs:                      10.110.112.35
Port:                     http  8080/TCP
TargetPort:               8080/TCP
Endpoints:                10.244.4.59:8080,10.244.2.58:8080,10.244.1.71:8080
Session Affinity:         None
Internal Traffic Policy:  Cluster
Events:                   <none>
~: kubectl get endpoints go-crud-with-probes -w
Warning: v1 Endpoints is deprecated in v1.33+; use discovery.k8s.io/v1 EndpointSlice
NAME                  ENDPOINTS                                            AGE
go-crud-with-probes   10.244.1.71:8080,10.244.2.58:8080,10.244.4.59:8080   4m48s
go-crud-with-probes   10.244.2.58:8080,10.244.4.59:8080                    4m52s
go-crud-with-probes   10.244.2.58:8080,10.244.4.59:8080                    4m54s
go-crud-with-probes   10.244.2.58:8080,10.244.4.59:8080                    4m54s
```

---
### startup probe success

Startup probe needed to do some initialization before starting the app in the container. 
If startup probe will fail the kubelet will kill the container.
Liveness and readiness probes will be executed only if startup probe will succeed.


```bash
~: kubectl logs pod/go-crud-with-probes-5575d7945c-dbdsn -f
2026/07/22 16:41:31 doing initialization
2026/07/22 16:41:46 initialization done
2026/07/22 16:41:50 startup route called
2026/07/22 16:41:50 readiness route called
2026/07/22 16:42:00 liveness route called
2026/07/22 16:42:00 readiness route called
2026/07/22 16:42:10 liveness route called
2026/07/22 16:42:10 readiness route called
2026/07/22 16:42:20 liveness route called
2026/07/22 16:42:20 readiness route called
```


# Some thoughts

1. Do not use same route for readiness and liveness probes. We do not want to route traffic to the pod that is not ready to accept traffic.
2. Use correct restart policy for pod. If you use `Always` restart policy then kubelet will restart the pod even if readiness probe will fail.
3. Make the liveness probe available for check a bit after readiness probe.
