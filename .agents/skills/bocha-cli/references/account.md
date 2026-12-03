# 凭据与余额

| 用户要做的事 | 命令 | 怎么判断结果 |
| --- | --- | --- |
| 查看生效密钥 | `bocha auth status --output json` | 离线读取 `source`（`env`、`keyring`、`none`）和脱敏的 `key_hint`。未配置也可以成功退出。 |
| 检查密钥是否可用 | `bocha auth status --verify --output json` | 调用余额接口。`verified` 表示该接口接受凭据；`rejected` 对应 HTTP 401；超时、限流等返回 `inconclusive`；未发起验证时为 `not_checked`。结合退出码处理。 |
| 查询可用金额 | `bocha balance --output json` | 读 `data.remaining`（人民币元）和毫秒时间戳 `timestamp`。零余额是有效结果。 |
| 保存或更换本机密钥 | `bocha auth set` | 用户在终端隐藏输入；非交互环境可从密码管理器将一行密钥传给 `bocha auth set --stdin`。保存成功后可按需验证。 |
| 删除本机保存项 | `bocha auth unset` | 移除当前系统用户的保存项。环境变量和平台上的密钥仍然有效；撤销平台密钥需在博查开放平台操作。 |

非空的 `BOCHA_API_KEY` 优先于系统凭据库，CLI 不自动读取项目中的 `.env`。当用户说“刚换了密钥却仍在用旧的”，先看 `source`；若为 `env`，更换钥匙串里的保存项不会改变当前进程的选择。密钥只经现有环境、隐藏输入或安全管道传入，排查时使用尾号。

macOS 使用当前用户钥匙串，Windows 使用凭据管理器，Linux 使用 Secret Service。容器和没有钥匙环服务的 Linux 可由运行环境注入 `BOCHA_API_KEY`。
