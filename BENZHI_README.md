# consistent-hash — Go 一致性哈希环与虚拟节点 HTTP 服务（含快照持久化）

Consistent hashing ring implementation with virtual nodes, node addition/removal
with minimal key migration, snapshot persistence, and HTTP API for dynamic
membership management.

## Build / Run / Test

```bash
go build -o consistent-hash .
./consistent-hash httpd -addr :8080 -replicas 100
go test ./...
```

## Evaluation Image

Evaluation-specific files (do not overwrite project Dockerfile/README):

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md` (this file)

Build and verify in container:

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
