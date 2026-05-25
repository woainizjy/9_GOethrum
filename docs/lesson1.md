# 实训1 区块结构与PoW共识实训

**实训项目名称：** 区块结构与PoW共识——AI辅助搭建区块链核心层

**实训项目学时：** 2学时

## 一、实训目的与原理

1. 理解区块的数据结构（Timestamp、PrevBlockHash、Hash、Nonce、Height），掌握"哈希链接"如何保证区块不可篡改。
2. 掌握工作量证明（Proof of Work）共识机制的原理：目标值 `target = 1 << (256 - targetBits)`，遍历 nonce 直到 `SHA256(data) < target`。
3. 理解 Merkle 树如何将多笔交易压缩为一个根哈希，以及它在 SPV 轻验证中的作用。
4. 掌握 BoltDB 键值数据库的使用方法，能够将区块数据持久化存储并通过迭代器遍历。
5. 能够借助 AI 编码工具（Windsurf Cascade）按照 TODO 提示完成 Go 语言代码实现，并理解每行代码的含义。

## 二、实训内容

1. 初始化 Go 项目，安装依赖（BoltDB、ripemd160），建立项目骨架。
2. 借助 AI 实现 `block.go`：Block 结构体定义、NewBlock 构造函数、gob 序列化/反序列化、HashTransactions 交易根哈希。
3. 借助 AI 实现 `proofofwork.go`：ProofOfWork 结构体、prepareData 数据拼接、Run 挖矿循环、Validate 验证。
4. 借助 AI 实现 `merkle_tree.go`：MerkleTree 和 MerkleNode 的递归构建。
5. 借助 AI 实现 `blockchain.go`：Blockchain 结构体、CreateBlockchain 创建创世链、NewBlockchain 打开已有链、MineBlock 挖新区块、Iterator 遍历、BoltDB 持久化。
6. 实现 `cli.go` 中 `createblockchain` 和 `printchain` 命令，编译运行并验证。

## 三、实训材料与仪器设备

1. 操作系统：Windows 10/11（64位）。
2. Go 语言环境（Go 1.21 及以上，运行 `go version` 验证）。
3. 代码编辑器：Windsurf（内置 Cascade AI 助手）或 VS Code + Go 扩展。
4. 老师提供的 GOethrum 项目脚手架代码包（含 TODO 注释的 `.go` 源文件、`go.mod`、`docs/` 目录）。
5. 终端工具：PowerShell 或 CMD（用于编译和运行命令行程序）。

## 四、实训方法与步骤

### 1. 环境准备与项目初始化

打开终端，进入工作目录，确认 Go 已安装：
```bash
go version
# 预期输出: go version go1.21.x windows/amd64
```

进入老师提供的 GOethrum 项目目录（已包含脚手架文件），运行依赖安装：
```bash
cd GOethrum
go mod tidy
```

确认项目结构：用编辑器打开项目，查看文件列表。每个 `.go` 文件中已有结构体定义和函数签名，函数体内含 `panic("TODO-x: ...")` 占位符，需要你逐步替换为实际代码。

设置节点环境变量（**本次实训全程使用此 ID**）：
```bash
set NODE_ID=3000
```

### 2. 实现工具函数（utils.go、base58.go）

**2.1 打开 `utils.go`**，阅读已有代码。该文件包含两个工具函数 `IntToHex` 和 `ReverseBytes`，已作为示例完整实现，无需修改。阅读代码理解：`IntToHex` 将 int64 转为大端字节序，`ReverseBytes` 原地翻转字节切片。

**2.2 打开 `base58.go`**，找到 TODO 注释。在 Windsurf 中选中 TODO 所在的函数，按 `Ctrl+L` 打开 Cascade，输入以下 Prompt：

```
请实现 Base58Encode 和 Base58Decode 函数。
Base58 字母表为 "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"（去掉了 0、O、I、l 四个易混淆字符）。
编码：大数除法取余 → 逆序 → 处理前导零字节。
解码：反向还原。
```

AI 返回代码后，**逐行阅读**，确认编码和解码逻辑正确，然后替换对应的 `panic("TODO")` 函数体。

**2.3 编译检查**：
```bash
go build ./...
```
如果有编译错误，根据错误提示修正。如果提示 `undefined: Transaction` 等其他文件的类型，属正常现象（后续文件尚未实现），可暂时忽略。

### 3. 实现区块结构（block.go）

**3.1 打开 `block.go`**，阅读顶部已保留的 Block 结构体定义：
```go
type Block struct {
    Timestamp     int64
    Transactions  []*Transaction
    PrevBlockHash []byte
    Hash          []byte
    Nonce         int
    Height        int
}
```

理解各字段含义：`Timestamp` 是出块时间戳，`PrevBlockHash` 是前一区块的哈希（形成链式结构），`Hash` 是本区块哈希，`Nonce` 是 PoW 挖矿随机数，`Height` 是区块高度。

**3.2 逐个实现 TODO 函数**。选中 `NewBlock` 函数的 TODO，在 Cascade 中输入：

```
请实现 NewBlock 函数：
1. 创建 Block 实例，填入参数 transactions、prevBlockHash、height
2. Timestamp 使用 time.Now().Unix()
3. 创建 ProofOfWork，调用 pow.Run() 获取 nonce 和 hash
4. 将 nonce 和 hash 赋值给区块并返回
```

同样方式依次实现：
- `NewGenesisBlock`：调用 NewBlock，prevBlockHash 传空，height 传 0
- `Serialize`：使用 `encoding/gob` 将 Block 编码为 `[]byte`
- `DeserializeBlock`：gob 解码还原 Block
- `HashTransactions`：收集所有交易的序列化数据，构建 Merkle 树，返回根哈希

**3.3 为 `NewBlock` 函数添加手写注释**（不是 AI 生成的模板注释），体现你对挖矿过程的理解，例如：
```go
// 【手写】先创建一个空区块，然后通过 PoW 暴力搜索 nonce
// PoW 会不断尝试 nonce 值，直到区块哈希满足难度目标
```

### 4. 实现工作量证明（proofofwork.go）

**4.1 打开 `proofofwork.go`**，阅读已保留的常量和结构体：
```go
const targetBits = 16  // 挖矿难度：哈希前16位为0

type ProofOfWork struct {
    block  *Block
    target *big.Int
}
```

**4.2 实现 `NewProofOfWork`**：在 Cascade 中输入：
```
实现 NewProofOfWork：
创建 big.Int target = 1，左移 (256 - targetBits) 位。
返回 &ProofOfWork{block, target}。
请解释 Lsh 的作用。
```

**4.3 实现 `prepareData`**：该函数将区块的 PrevBlockHash、HashTransactions()、Timestamp、targetBits、nonce 拼接成一个字节切片，供 SHA-256 哈希。在 Cascade 中输入：
```
实现 prepareData(nonce int) []byte：
用 bytes.Join 拼接：PrevBlockHash, HashTransactions(), IntToHex(Timestamp), IntToHex(targetBits), IntToHex(nonce)
```

**4.4 实现 `Run`**：这是挖矿核心。在 Cascade 中输入：
```
实现 PoW 的 Run() (int, []byte)：
从 nonce=0 开始循环，每次调用 prepareData(nonce) → sha256.Sum256 → 将哈希转为 big.Int → 与 target 比较。
如果 hashInt < target，挖矿成功，返回 nonce 和 hash。
每发现一个合法哈希时打印 "\r%x" 显示哈希值。
```

**4.5 实现 `Validate`**：用区块已有的 Nonce 重新计算哈希，检查是否 < target。

**4.6 修改 `targetBits` 观察效果**：将 `targetBits` 分别改为 12 和 20，重新编译运行 `createblockchain`，观察挖矿耗时的变化。记录实验数据：

| targetBits | 挖矿耗时（秒） | 哈希前导零个数 |
|------------|----------------|--------------|
| 12         |                |              |
| 16         |                |              |
| 20         |                |              |

### 5. 实现 Merkle 树（merkle_tree.go）

**5.1 打开 `merkle_tree.go`**，阅读已保留的结构体定义。在 Cascade 中输入：
```
请实现 NewMerkleTree 和 NewMerkleNode：
1. 叶子节点：Data = SHA256(交易数据)
2. 如果交易数为奇数，复制最后一个节点凑偶数
3. 两两配对，父节点 Data = SHA256(left.Data + right.Data)
4. 递归直到只剩根节点
```

理解要点：Merkle 树的根哈希可以用来快速验证某笔交易是否在区块中，不需要下载所有交易数据。

### 6. 实现区块链持久化（blockchain.go）

**6.1 打开 `blockchain.go`**，阅读已保留的结构体和常量：
```go
const dbFile = "blockchain_%s.db"  // %s = nodeID
const blocksBucket = "blocks"

type Blockchain struct {
    tip []byte      // 最新区块的哈希
    db  *bolt.DB    // BoltDB 数据库句柄
}
```

理解 BoltDB 存储模型：Bucket "blocks" 中，`key = 区块哈希 → value = 序列化的区块`，另有特殊 key `"l"` 存储最新区块哈希（链尾指针）。

**6.2 依次实现以下函数**（每个函数用 AI 辅助，生成后逐行阅读）：

- `CreateBlockchain(address, nodeID)`：打开 DB → 创建 Bucket → 构造创世 coinbase 交易 → NewGenesisBlock → 存入 DB → 设置 "l" 为创世区块哈希
- `NewBlockchain(nodeID)`：打开已有 DB → 读取 "l" 获取链尾哈希
- `MineBlock(transactions)`：创建新区块 → 存入 DB → 更新 "l"
- `Iterator()` 和 `Next()`：从链尾向创世区块方向遍历
- `GetBestHeight()`：读取链尾区块的 Height
- `GetBlock(blockHash)`：按哈希查询单个区块
- `GetBlockHashes()`：遍历所有区块收集哈希列表
- `FindTransaction(ID)`：按交易 ID 搜索
- `AddBlock(block)`：将接收到的区块存入 DB（P2P 同步用，第3课会用到）
- `CloseDB()`：关闭数据库

**6.3 重点理解 CreateBlockchain 的流程**——为该函数添加手写注释：
```go
// 【手写】创世区块是区块链的第一个区块
// 它包含一笔 coinbase 交易，将初始奖励发给指定地址
// 之后所有区块都通过 PrevBlockHash 链接到这个创世区块
```

### 7. 实现 CLI 命令并编译运行

**7.1 打开 `cli.go`**，找到 `createBlockchain` 函数的 TODO（已保留为示例代码，无需修改）和 `printChain` 函数（同样已保留）。

**7.2 打开 `main.go`**，确认入口代码已存在：
```go
func main() {
    cli := CLI{}
    cli.Run()
}
```

**7.3 编译项目**：
```bash
go build -o GOethrum.exe .
```

如有编译错误，逐一排查。常见问题：
- `undefined: XXX` → 检查对应文件是否缺少函数实现
- `imported and not used` → 删除未使用的 import 或添加 `var _ = xxx` 占位

**7.4 创建区块链并验证**：
```bash
set NODE_ID=3000

# 创建钱包（此命令需要第2课的 wallet.go，若尚未实现可使用老师提供的临时地址）
GOethrum.exe createwallet
# 记录输出的钱包地址，例如: 1A2B3C4D...

# 用该地址创建区块链（会挖创世区块，需等待数秒）
GOethrum.exe createblockchain -address <你的钱包地址>
# 预期输出: 区块链创建成功!

# 打印区块链
GOethrum.exe printchain
```

预期 `printchain` 输出类似：
```
============ 区块 0 ============
哈希:     0000xxxxxxxxxxxxxx...
前块哈希: （空，创世区块）
时间戳:   1716012345
Nonce:    12345
PoW 验证: true
```

确认：哈希值前缀包含多个 0（由 targetBits 决定），PoW 验证为 true。

## 五、实训结果与分析

1. 记录 `createblockchain` 命令的完整输出，包括创世区块的哈希值和挖矿耗时。
2. 记录 `printchain` 命令的输出，标注区块的各字段含义（Hash、PrevBlockHash、Nonce、PoW 验证结果）。
3. 填写不同 `targetBits` 的挖矿耗时对比表（步骤 4.6），分析难度与耗时的关系：targetBits 每增加 1，理论搜索空间翻倍。
4. 粘贴 `proofofwork.go` 中 `Run()` 函数的完整代码及手写注释截图。
5. 回答：如果有人篡改了第 2 个区块的交易数据，会导致什么连锁反应？（提示：哈希值改变 → 后续所有区块的 PrevBlockHash 不匹配 → 整条链验证失败）

## 六、实训注意事项

1. 环境变量 `NODE_ID` 必须在每次打开新终端时重新设置（`set NODE_ID=3000`），否则程序默认使用 `3000`，但数据库文件名依赖此变量。
2. 如果 `createblockchain` 报错"区块链已存在"，说明 `blockchain_3000.db` 文件已存在，需手动删除后重新创建：`del blockchain_3000.db`。
3. `targetBits` 不要设置太大（超过 24），否则挖矿时间可能超过数分钟，实训时间内无法完成。建议实验时依次尝试 12、16、20。
4. AI 生成的代码必须逐行阅读理解后再使用。关键函数（`Run`、`CreateBlockchain`）必须添加手写注释，注释需体现你对原理的理解，而非简单重复函数名。
5. 编译时如果出现大量 `undefined` 错误，是因为其他文件（如 `transaction.go`、`wallet.go`）中的 TODO 尚未实现。这些是第 2 课的内容，本次实训只需确保第 1 课相关文件编译通过即可。可以先注释掉报错的调用。

## 总结与思考

1. 如果把 `targetBits` 从 16 改成 24，挖矿时间大约变为原来的多少倍？请用搜索空间的概念解释。
2. BoltDB 中使用 key `"l"` 存储最新区块哈希。如果程序在写入新区块后、更新 `"l"` 之前崩溃，会发生什么？如何避免？（提示：BoltDB 的事务机制）
3. 比特币每 2016 个区块（约两周）调整一次 `targetBits`。如果不调整，随着全网算力增长会出现什么问题？
