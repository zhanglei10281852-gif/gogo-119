# BENZHI_README

## 项目说明

- 项目：zhanglei10281852-gif/gogo-119
- 项目用途：Belfry reads place notation and works out what it rings: the rows of a lead, the plain course and how many leads it takes, the path one bell walks, whether a touch rings any row twice, and how much of what a listener would call music is in it. It is written in Go with the standard library only, builds offline, and runs as a single static binary.
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/belfry

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-119-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-119-arm64 linux/arm64
docker run -it benzhi-task-119-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-119-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/touch -run "^TestComposedTouchKnowsItsMethod$" -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
