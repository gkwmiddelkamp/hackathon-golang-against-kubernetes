
# Cleanup
To clean up after yourself, shut down tilt and run these commands
```bash
kind delete clusters hackathon-test
docker rm -f kind-registry
```