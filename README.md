# go-im

`go-im` 是一个用 Go 编写的本地优先即时通讯演示项目。它保持了小体量、单二进制的特点，同时补齐了本地开发、CI 校验、Docker 打包和可重复冒烟验证所需的工程化基线。

## 项目定位

- 这是一个 Demo 级 IM：单进程、内存历史、浏览器界面、WebSocket 聊天。
- 这轮工程化目标是：容易运行、容易验证、容易打包、容易交给下一位开发者继续维护。
- 本轮非目标：持久化、认证、断线重连、分布式部署。

## 仓库说明

- 远程仓库：`https://github.com/wjh4sg/IM`
- 默认分支：`main`
- 开源协议：MIT
- 这个仓库面向公开展示和协作交接，目标是稳定的 Go 演示工程，不是生产级消息服务。

## 快速启动

POSIX 或 CI 风格入口：

```bash
make run
```

Windows PowerShell 7 入口：

```powershell
./scripts/run.ps1
```

启动后打开：

```text
http://127.0.0.1:8080
```

再开几个浏览器标签页或不同浏览器，用不同昵称加入同一个房间，就能看到实时聊天效果。

## 本地开发命令

POSIX 与 CI 的标准入口：

```bash
make fmt
make test
make test-race
make vet
make build
make run
make smoke
make docker-build
```

说明：

- `make` 是 POSIX 环境和 CI 的标准入口。
- 在 Windows 上优先使用下面的 PowerShell 脚本，不要默认认为本机 `make.exe` 与 Ubuntu runner 的行为完全一致。

产物与接口：

- POSIX 构建产物：`bin/go-im`
- 信息端点：`GET /infoz`
- 健康端点：`GET /healthz`

## Windows PowerShell 工作流

Windows 标准入口：

```powershell
./scripts/test.ps1
./scripts/build.ps1
./scripts/run.ps1
./scripts/smoke.ps1
```

Windows 构建产物：

```text
bin\go-im.exe
```

## Docker 使用方式

构建镜像：

```bash
docker build -t go-im:dev .
```

运行容器时显式指定监听地址，保证容器外可以访问：

```bash
docker run --rm -p 8080:8080 -e IM_ADDR=0.0.0.0:8080 go-im:dev
```

然后访问：

```text
http://127.0.0.1:8080
```

## 配置说明

应用通过环境变量配置，示例文件见 `.env.example`。

| 变量 | 默认值 | 说明 |
|---|---|---|
| `IM_ADDR` | `127.0.0.1:8080` | HTTP 监听地址 |
| `IM_HISTORY_LIMIT` | `50` | 每个房间保留的内存历史条数 |
| `IM_SHUTDOWN_TIMEOUT` | `5s` | 优雅停机超时时间 |

示例：

```powershell
$env:IM_ADDR = '127.0.0.1:18080'
$env:IM_HISTORY_LIMIT = '100'
./scripts/run.ps1
```

运行时端点：

- `GET /healthz` 返回 `200 ok`
- `GET /infoz` 返回 JSON 格式的构建元数据

构建元数据字段：

```json
{
  "name": "go-im",
  "version": "dev",
  "commit": "unknown",
  "builtAt": "unknown"
}
```

## 验证与 CI

本地验证命令与 GitHub Actions 对齐：

```bash
go test ./...
go test -race ./...
go vet ./...
make build
make smoke
docker build -t go-im:dev .
```

GitHub CI 位于 `.github/workflows/ci.yml`，会执行：

- 使用 `gofmt` 做格式检查
- 单元与集成测试
- 竞态测试
- `go vet`
- 注入版本元数据后的构建
- 冒烟验证
- Docker 镜像构建

GitHub Actions 触发方式：

- `push` 自动触发
- `pull_request` 自动触发
- 在 Actions 页面通过 `workflow_dispatch` 手动触发

本地模拟 CI：

- Windows 路径：`./scripts/test.ps1`、`./scripts/build.ps1`、`./scripts/smoke.ps1`
- 近似 Ubuntu runner 路径：`act push -j ubuntu -P ubuntu-latest=catthehacker/ubuntu:act-latest --container-architecture linux/amd64`
- POSIX shell 路径：`bash ./scripts/smoke.sh`

## 当前边界

- 消息只保存在内存中，服务停止后历史会消失。
- 默认监听地址仅绑定本机回环，避免误暴露到局域网。
- Windows 冒烟脚本会校验启动和接口响应后结束进程；优雅信号处理由 Go 测试和 POSIX 冒烟路径负责验证。
- 这个仓库目前是一个工程化较完整的演示与协作基线，不是生产级 IM 服务。
