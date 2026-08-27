基于 Go 实现的农场 IoT 灌溉治理 Web 项目，一款支持策略审批、分批发布、天气保护、设备回报与定时灌溉的控制平面服务。

# 灯塔·田野评测环境

构建项目：

```bash
GOTOOLCHAIN=local go build ./...
```

运行测试：

```bash
GOTOOLCHAIN=local go test ./... -count=1
```

构建评测镜像：

```bash
./build_benzhi_docker.sh dengta-field-benzhi linux/amd64
```
