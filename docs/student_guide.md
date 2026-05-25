# GOethrum 实训指导手册

> 本手册是 GOethrum 区块链实训项目的总纲，涵盖环境准备、项目结构、AI 使用规范和命令速查。  
> 每次课的详细操作步骤请参阅对应的实训指导书（`lesson1.md` ~ `lesson4.md`）。

---

## 一、实训项目概述

GOethrum 是一个用 Go 语言从零搭建的简易区块链系统，覆盖区块链核心技术栈：

| 实训 | 主题 | 核心模块 | 学时 |
|------|------|---------|------|
| 实训 1 | 区块结构与 PoW 共识 | block.go, proofofwork.go, merkle_tree.go, blockchain.go | 2 |
| 实训 2 | 钱包系统与 UTXO 交易模型 | wallet.go, wallets.go, transaction.go, utxo_set.go | 2 |
| 实训 3 | P2P 网络与区块同步 | network.go, jsonrpc.go | 2 |
| 实训 4 | Web 可视化与综合联调 | server.go, miner.go, web/index.html, chrome-wallet/ | 2 |

实训采用 **脚手架模式**：老师提供的代码包中，每个 `.go` 文件已包含结构体定义和函数签名，函数体内含 `panic("TODO-x: ...")` 占位符。学生借助 AI 工具（Windsurf Cascade）按照 TODO 提示和实训指导书中的 Prompt 逐步实现代码，最终完成完整的区块链系统。

---

## 二、环境准备

### 1. 安装 Go 语言
- 下载地址：https://go.dev/dl/
- 版本要求：**Go 1.21 或更高**
- 验证安装：
```bash
go version
# 预期输出: go version go1.21.x windows/amd64
```

### 2. 安装代码编辑器
- **推荐**：Windsurf（内置 Cascade AI 助手，按 `Ctrl+L` 打开对话框）
- 备选：VS Code + Go 扩展、GoLand

### 3. 获取项目脚手架
从老师处获取 GOethrum 项目压缩包，解压后进入目录：
```bash
cd GOethrum
go mod tidy
# 自动下载依赖：bbolt、ripemd160 等
```

### 4. 设置环境变量
每次打开新终端时，必须设置节点 ID：
```bash
set NODE_ID=3000
```
此变量决定数据库文件名（`blockchain_3000.db`）和网络端口（TCP 3000、JSON-RPC 8545、Web 8080）。

---

## 三、AI 使用规范

### 允许的用法
- 选中 TODO 代码块 → `Ctrl+L` 打开 Cascade → 输入实训指导书中提供的 Prompt → AI 生成代码
- 让 AI 解释不理解的语法或函数（如 `big.Int.Lsh`、`ecdsa.Sign`）
- 让 AI 帮忙排查编译错误和运行时 panic
- 让 AI 画架构图、流程图辅助理解

### 禁止的行为
- 直接复制 AI 输出的代码而不逐行阅读和理解
- 让 AI 直接撰写实验报告或回答思考题
- 从同学处复制 AI 生成的代码

### 手写注释要求
每个核心函数（如 `Run`、`CreateBlockchain`、`Sign`、`handleVersion`）必须包含 **手写注释**，格式以 `// 【手写】` 开头，体现你对原理的理解。例如：

```go
// 【手写】target 左移 (256-16)=240 位
// 意味着合法哈希的前 16 位二进制必须全为 0
// targetBits 越大 → target 越小 → 满足条件越难 → 挖矿越慢
target.Lsh(target, uint(256-targetBits))
```

AI 生成的模板注释（如 `// NewBlock creates a new block`）**不计分**。

---

## 四、脚手架代码使用说明

### TODO 占位符格式
每个待实现的函数体内包含如下占位符：
```go
func (pow *ProofOfWork) Run() (int, []byte) {
    panic("TODO-1: 请实现 PoW 挖矿循环")
}
```

### 实现步骤
1. **阅读 TODO 上方的注释**——说明了函数功能、输入输出和实现提示
2. **在 Cascade 中输入实训指导书提供的 Prompt**——获取 AI 生成的代码
3. **逐行阅读 AI 代码**——确认逻辑正确，必要时手动修改
4. **替换 `panic("TODO-x")` 为实际代码**
5. **添加手写注释**
6. **编译验证**：`go build -o GOethrum.exe .`

### 示例代码
部分函数已作为示例完整保留（如 `utils.go` 全文、`NewCoinbaseTX`、`commandToBytes` 等），供参考学习，无需修改。

---

## 五、各次实训命令速查

### 实训 1：区块结构与 PoW
```bash
set NODE_ID=3000
go build -o GOethrum.exe .
GOethrum.exe createwallet
GOethrum.exe createblockchain -address <地址>
GOethrum.exe printchain
```

### 实训 2：钱包与 UTXO 交易
```bash
GOethrum.exe createwallet                                          # 创建钱包
GOethrum.exe listaddresses                                         # 列出所有地址
GOethrum.exe getbalance -address <地址>                             # 查询余额
GOethrum.exe send -from <发送方> -to <接收方> -amount 10 -mine      # 转账（本地挖矿）
GOethrum.exe reindexutxo                                           # 重建 UTXO 集
```

### 实训 3：P2P 网络
```bash
# 终端 1 — 中心节点
set NODE_ID=3000
GOethrum.exe startnode

# 终端 2 — 矿工节点
set NODE_ID=3001
copy blockchain_3000.db blockchain_3001.db
GOethrum.exe createwallet
GOethrum.exe startnode -miner <矿工地址>

# 终端 3 — 发起交易
set NODE_ID=3000
GOethrum.exe send -from <发送方> -to <接收方> -amount 5
```

### 实训 4：Web 可视化
```bash
set NODE_ID=3000
GOethrum.exe createblockchain -address <地址>    # 先创建链
GOethrum.exe startweb                            # 启动 Web + JSON-RPC
# 浏览器访问 http://localhost:8080
```

---

## 六、常见问题排查

| 问题 | 原因 | 解决方案 |
|------|------|---------|
| `区块链不存在，请先创建` | 未执行 `createblockchain` | 先运行 `createblockchain` 命令 |
| `区块链已存在` | `blockchain_3000.db` 已存在 | `del blockchain_3000.db` 后重新创建 |
| `余额不足` | UTXO 中没有足够的可花费输出 | 先挖矿获取奖励，或检查地址是否正确 |
| `交易签名验证失败` | 发送方地址不在本地钱包中 | 确认使用本地 `createwallet` 生成的地址 |
| `节点不可达` | 目标节点未启动 | 先启动中心节点（端口 3000） |
| 编译报错 `undefined: XXX` | TODO 函数尚未实现 | 按实训顺序依次完成 TODO，或注释掉暂不需要的调用 |
| `cannot find module` | 依赖未下载 | 运行 `go mod tidy` |
| `bind: address already in use` | 上次进程未退出 | `taskkill /F /IM GOethrum.exe` 强制终止 |
| 钱包文件丢失 | 删除了 `wallet_3000.dat` | 必须同时删除 `blockchain_3000.db` 重新开始 |
| gob 反序列化 panic | 未注册椭圆曲线类型 | 确保 `gob.Register(elliptic.P256())` 在 encode/decode 前调用 |

---

## 七、项目文件清单

```
GOethrum/
├── main.go                # 程序入口
├── cli.go                 # CLI 命令行接口（跨课公用，逐课解锁命令）
├── block.go               # [实训1] 区块结构与序列化
├── proofofwork.go         # [实训1] PoW 工作量证明
├── merkle_tree.go         # [实训1] Merkle 树
├── blockchain.go          # [实训1] 区块链 + BoltDB 持久化
├── base58.go              # [实训1] Base58 编解码
├── utils.go               # [实训1] 工具函数（示例，无需修改）
├── wallet.go              # [实训2] 钱包（ECDSA 密钥对、地址生成）
├── wallets.go             # [实训2] 钱包集合管理与持久化
├── transaction.go         # [实训2] 交易结构（UTXO 模型、签名验证）
├── utxo_set.go            # [实训2] UTXO 集缓存与查询
├── network.go             # [实训3] P2P 网络通信（TCP 消息协议）
├── jsonrpc.go             # [实训3] JSON-RPC 2.0 服务器
├── server.go              # [实训4] Web REST API 服务器
├── miner.go               # [实训4] 后台挖矿引擎
├── web/
│   └── index.html         # [实训4] Web 区块浏览器前端
├── chrome-wallet/
│   ├── manifest.json      # [实训4] Chrome 扩展配置
│   ├── popup.html         # [实训4] Chrome 钱包界面
│   ├── popup.js           # [实训4] Chrome 钱包逻辑
│   └── ethers-5.7.2.umd.min.js  # ethers.js 库
├── docs/
│   ├── student_guide.md   # 本手册（总纲）
│   ├── lesson1.md         # 实训1 指导书
│   ├── lesson2.md         # 实训2 指导书
│   ├── lesson3.md         # 实训3 指导书
│   └── lesson4.md         # 实训4 指导书
├── go.mod                 # Go 模块定义
├── go.sum                 # 依赖校验
└── README.md              # 项目说明
```

---

## 八、实训进度自查表

完成每次实训后，请对照以下清单确认：

### 实训 1 完成标准
- [ ] `block.go` 所有 TODO 已实现，编译通过
- [ ] `proofofwork.go` 所有 TODO 已实现，`Run()` 有手写注释
- [ ] `merkle_tree.go` 所有 TODO 已实现
- [ ] `blockchain.go` 所有 TODO 已实现，`CreateBlockchain` 有手写注释
- [ ] `base58.go` 所有 TODO 已实现
- [ ] `createblockchain` 和 `printchain` 命令运行正常
- [ ] 记录了不同 `targetBits` 的挖矿耗时对比数据

### 实训 2 完成标准
- [ ] `wallet.go` 所有 TODO 已实现
- [ ] `wallets.go` 所有 TODO 已实现
- [ ] `transaction.go` 所有 TODO 已实现，`Sign()` 有手写注释
- [ ] `utxo_set.go` 所有 TODO 已实现
- [ ] `cli.go` 第 2 课命令已实现
- [ ] 完成至少 2 笔转账，余额变化记录正确

### 实训 3 完成标准
- [ ] `network.go` 所有 TODO 已实现，`handleVersion` 有手写注释
- [ ] `jsonrpc.go` 所有 TODO 已实现
- [ ] `cli.go` `startnode` 命令已实现
- [ ] 3 终端多节点测试通过，区块同步成功
- [ ] curl 测试 JSON-RPC 接口有记录

### 实训 4 完成标准
- [ ] `server.go` 所有 TODO 已实现
- [ ] `miner.go` 所有 TODO 已实现，`mineLoop` 有手写注释
- [ ] `web/index.html` 所有 TODO 已实现
- [ ] `cli.go` `startweb` 命令已实现
- [ ] 浏览器全链路测试通过（创建钱包→挖矿→转账→查看区块）
- [ ] 余额变化记录表已填写
