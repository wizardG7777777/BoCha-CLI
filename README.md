# BochaCLI

BochaCLI 0.1.0 是直接调用博查 API 的 Go 命令行工具，支持网页搜索、AI 搜索、语义重排、Jev 决策和余额查询。

Agent 使用本项目时，可以从 [BochaCLI Skill](.agents/skills/bocha-cli/SKILL.md) 进入。[任务选型](.agents/skills/bocha-cli/references/best_practise.md)按交付物选择功能，[命令目录](.agents/skills/bocha-cli/references/cli_usage.md)按子命令查参数和结果字段。

## 构建

在 macOS 上使用 Go 1.27.2 和 Make。项目通过 `.go-version` 和 `go.mod` 记录版本，Make 会检查本地编译器的补丁版本。

```sh
make test
make build      # 生成当前机器的 dist/bocha
make release    # 生成 macOS、Linux、Windows 的 amd64 和 arm64 二进制
```

从 `dist` 选择目标系统与 CPU 架构匹配的文件。macOS 和 Linux 可将其重命名为 `bocha`，Windows 使用 `bocha.exe`。复制到目标机器即可运行，目标机器无需安装 Go。下文示例假设可执行文件在 PATH 中，本机构建后也可直接运行 `./dist/bocha --help`。

## 自动检查与 GitHub Release

[Build and release 工作流](.github/workflows/release.yml) 在 PR 和推送到 `main` 时自动运行。Linux、macOS、Windows 三个原生 runner 各自执行 `go vet`、单测、构建及离线启动检查。Linux runner 另外执行一次 `make release`，交叉编译六个目标。测试使用本地模拟服务或虚构凭据，仓库无需配置博查密钥。

| 下载目标 | amd64 | arm64 |
| --- | --- | --- |
| macOS | Intel Mac | Apple Silicon，如 M3 Max |
| Linux | x86-64 服务器或 PC | ARM64 服务器或设备 |
| Windows | Intel / AMD 64 位 PC | Windows on Arm |

macOS、Linux 下载 `.tar.gz`，解压得到 `bocha`；Windows 下载 `.zip`，解压得到 `bocha.exe`。每次构建在 Actions 的 `bocha-packages` artifact 中提供六个压缩包和 `SHA256SUMS`。从同一目录校验全部下载文件可用 `sha256sum -c SHA256SUMS`，macOS 也可用 `shasum -a 256 -c SHA256SUMS`。

已有标签也能使用后来加入 `main` 的工作流。下面两条命令分别用于试构建和正式发布，按目的选一条：

```sh
gh workflow run release.yml --ref main -f tag=v0.1.0
gh workflow run release.yml --ref main -f tag=v0.1.0 -f publish=true
```

对于后续版本，在待发布提交中更新 CLI 的版本号，推送匹配的 `v<版本号>` 标签即可触发正式发布。工作流只在三个系统验证成功、可执行文件版本与标签匹配、附件校验通过后创建 Release，并上传同一次构建的产物。

## 配置凭据

```sh
bocha auth set               # 交互输入，终端隐藏字符
bocha auth status            # 本地查看来源和脱敏尾号
bocha auth status --verify   # 验证当前凭据是否能通过余额接口鉴权
bocha auth unset             # 移除本机保存项
```

本机保存项使用 macOS 钥匙串、Windows 凭据管理器或 Linux Secret Service。Linux 无桌面服务和 CI 可向进程注入 `BOCHA_API_KEY`。环境变量优先于保存项，CLI 不会自动读取项目里的 `.env`。密码管理器可以将一行密钥直接传给 `bocha auth set --stdin`。

## 使用

```sh
bocha web search "杭州博物馆" --count 5 --summary --output json
bocha web search "杭州博物馆" --count 5 --rerank
bocha ai search "杭州在哪里" --answer=false
bocha ai search "杭州在哪里" --stream --output jsonl
bocha balance
bocha jev models
```

独立重排和 Jev 决策均接受 `--input request.json` 或 `--stdin`。例如在 Bash 或 zsh 中运行：

```sh
printf '%s\n' '{"query":"退款到账","documents":["物流状态","退款三个工作日到账"],"top_n":1}' | bocha rerank --stdin --output json
printf '%s\n' '{"state":"客户询问退款进度","questions":{"refund":{"type":"noul","instructions":"是否涉及退款？"}}}' | bocha jev decide --stdin --output json
```

`--rerank` 在至少有两条候选时额外调用一次计费接口。仅重排失败时，网页搜索仍返回原结果，JSON 的 `rerank.status` 记为 `failed`。默认每步超时 60 秒，额外重试 0 次。AI 流式输出按到达顺序写出，收到 `done` 才算成功。脚本可用 `--output-file <path>` 在成功时替换目标文件。

退出码 0 表示成功，1 表示远端、存储、I/O 或响应错误，2 表示用法、输入或本地凭据配置错误。各命令的参数可用 `--help` 查询。[完整命令约定](bocha_reference/bocha-cli.api-and-mcp.md)

## 0.1.0 验证范围

在 Apple M3 Max 上使用真实账号验证了网页搜索加重排、独立重排、AI 搜索的来源和 SSE 事件、Jev 混合问题决策、模型列表与账户余额。账户鉴权验证复用余额接口。自动化回归使用本地 HTTP 服务，覆盖重复的流序号、提前断流、重排失败、有限重试、文件替换和脱敏输出。

macOS 钥匙串和 Linux ARM64 的 Secret Service 均使用隔离的临时凭据项完成跨进程读写和删除。具备可用系统凭据库时，可用 `BOCHA_TEST_NATIVE_KEYRING=1 go test -run '^TestNativeKeyring$' -count=1` 重跑。另已验证无 Secret Service 的 Linux 容器使用环境变量。Windows amd64、arm64 已验证交叉编译和 PE 架构，原生凭据管理器仍需 Windows 机器验证。
