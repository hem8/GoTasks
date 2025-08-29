### Instructions to execute project


Build image
```bash
podman build . -t <docker hub>/<docker user>/<image tag name>:<image tag version>

sample as below :
podman build . -t docker.io/hemdocker08/fooddel-service-sample:v02
```
Run application
``` bash
podman compose -f docker-compose.yaml up -d

NOTE:
make sure built image tag is updated in docker compose yml
