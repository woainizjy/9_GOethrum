# GOethrum - Go 语言区块链实训项目

> 区块链原理与设计 · 职业本科区块链学院 · 实训教学项目

## 项目简介

GOethrum 是一个用 Go 语言从零构建的本地区块链系统，涵盖区块链核心技术的完整实现，用于教学实训。

## 功能特性

- **区块结构**：含 Merkle Root、时间戳、Nonce、区块高度
- **PoW 共识**：SHA-256 工作量证明挖矿，可调节难度
- **钱包系统**：ECDSA P256 椭圆曲线密钥对，Base58Check 地址编码
- **UTXO 交易**：多输入多输出交易、Coinbase 奖励、数字签名验证
- **持久化存储**：BoltDB 键值数据库存储区块与 UTXO
- **CLI 命令行**：完整的命令行交互界面
- **P2P 网络**：TCP 节点通信、区块同步、交易广播
- **Web 浏览器**：REST API + 前端界面，可视化查看区块链状态

## 快速开始

### 环境要求
- Go 1.21+
- Windows / macOS / Linux

### 编译运行

```bash
# 下载依赖
go mod tidy

# 编译
go build -o GOethrum.exe .

# 设置节点 ID
set NODE_ID=3000          # Windows
export NODE_ID=3000       # macOS/Linux

# 创建钱包
./GOethrum createwallet

# 创建区块链
./GOethrum createblockchain -address <你的钱包地址>

# 查看区块链
./GOethrum printchain
```

### 转账示例

```bash
# 创建第二个钱包
./GOethrum createwallet

# 转账 10 币
./GOethrum send -from <地址A> -to <地址B> -amount 10 -mine

# 查询余额
./GOethrum getbalance -address <地址A>
./GOethrum getbalance -address <地址B>
```

### 启动 Web 浏览器

```bash
./GOethrum startweb
# 访问 http://localhost:8080
```

### 多节点网络

```bash
# 终端1：中心节点
set NODE_ID=3000
./GOethrum startnode

# 终端2：矿工节点
set NODE_ID=3001
copy blockchain_3000.db blockchain_3001.db
./GOethrum startnode -miner <矿工地址>
```

## CLI 命令列表

| 命令 | 说明 |
|------|------|
| `createblockchain -address ADDR` | 创建区块链 |
| `createwallet` | 创建新钱包 |
| `listaddresses` | 列出所有地址 |
| `getbalance -address ADDR` | 查询余额 |
| `send -from A -to B -amount N -mine` | 转账 |
| `printchain` | 打印所有区块 |
| `reindexutxo` | 重建 UTXO 集 |
| `startnode -miner ADDR` | 启动 P2P 节点 |
| `startweb` | 启动 Web 浏览器 |

## 项目结构

```
├── main.go           # 入口
├── block.go          # 区块结构
├── blockchain.go     # 区块链 + 持久化
├── proofofwork.go    # PoW 共识
├── merkle_tree.go    # Merkle 树
├── transaction.go    # UTXO 交易
├── wallet.go         # 钱包 (ECDSA)
├── wallets.go        # 钱包集合
├── utxo_set.go       # UTXO 缓存
├── network.go        # P2P 网络
├── cli.go            # 命令行接口
├── server.go         # Web API
├── base58.go         # Base58 编解码
├── utils.go          # 工具函数
├── web/index.html    # 前端页面
└── docs/             # 教学文档
```

## 教学文档

- [第1次课：区块结构 + PoW + 持久化](docs/lesson1.md)
- [第2次课：钱包系统 + UTXO 交易](docs/lesson2.md)
- [第3次课：P2P 网络与区块同步](docs/lesson3.md)
- [第4次课：Web 可视化 + 综合联调](docs/lesson4.md)
- [学生实操手册](docs/student_guide.md)

## 技术栈

- **语言**：Go 1.21
- **存储**：BoltDB (go.etcd.io/bbolt)
- **密码学**：crypto/ecdsa, crypto/sha256, golang.org/x/crypto/ripemd160
- **网络**：net (TCP), net/http (REST API)
- **前端**：原生 HTML/CSS/JavaScript
