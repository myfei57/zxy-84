基于 Go 实现的 CrushPlant 破碎筛分给料与除铁控制平台项目，一款产线控制后端服务，完成给料顺序门控、破碎状态落盘、除铁联锁、筛分给料、料位标定、皮带秤映射、电流基线、停机顺序与审计记录。

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/crushplant -addr :8080 -data ./data -web ./web
```

健康检查：`curl http://localhost:8080/healthz`

总览页面：`http://localhost:8080/web/index.html`

## Docker

```bash
bash build_benzhi_docker.sh crushplant linux/amd64
docker run --rm -p 8080:8080 crushplant bash -c 'go run ./cmd/crushplant -addr :8080 -data /tmp/data -web /app/web'
```
