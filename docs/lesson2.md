# 实训2 钱包系统与UTXO交易模型实训

**实训项目名称：** 钱包系统与UTXO交易模型——AI辅助实现数字资产转移

**实训项目学时：** 2学时

## 一、实训目的与原理

1. 理解椭圆曲线密码学（ECDSA P256）在区块链中的应用，掌握私钥→公钥→地址的完整生成流程：公钥经 SHA-256 → RIPEMD-160 双重哈希后加版本号前缀和校验和，最终 Base58 编码为可读地址。
2. 掌握 UTXO（Unspent Transaction Output）模型的核心思想：余额不是存储在某个账户中的数字，而是分散在区块链上所有"锁定给你的、尚未被花费的交易输出"之和。
3. 理解交易签名与验证的流程：发送方用 ECDSA 私钥对交易的 TrimmedCopy 进行签名，接收方（节点）用发送方公钥验证签名合法性，防止伪造交易。
4. 掌握 UTXO 集（UTXOSet）的作用：将所有未花费输出缓存到 BoltDB 独立 Bucket 中，避免每次查余额都要遍历整条链。
5. 能够借助 AI 工具按 TODO 提示完成钱包、交易、UTXO 集的代码实现，并通过 CLI 完成创建钱包、查询余额、转账的完整操作。

## 二、实训内容

1. 借助 AI 实现 `wallet.go`：ECDSA 密钥对生成（P256 曲线）、公钥哈希计算（HashPubKey）、地址生成（GetAddress）、地址验证（ValidateAddress）。
2. 借助 AI 实现 `wallets.go`：钱包集合管理、CreateWallet 创建新钱包、SaveToFile / LoadFromFile 文件持久化、ImportWallet 导入私钥。
3. 借助 AI 实现 `transaction.go`：TXInput / TXOutput / Transaction 结构体、NewCoinbaseTX 矿工奖励交易、NewUTXOTransaction 普通转账交易、Sign 签名、Verify 验证。
4. 借助 AI 实现 `utxo_set.go`：FindSpendableOutputs 查找可花费输出、FindUTXO 查询某地址余额、Update 新区块后增量更新。
5. 实现 `cli.go` 中第 2 课相关命令（createwallet、listaddresses、getbalance、send、reindexutxo），编译运行并验证完整转账流程。

## 三、实训材料与仪器设备

1. 操作系统：Windows 10/11（64位）。
2. Go 语言环境（Go 1.21 及以上），已完成实训 1 的项目编译。
3. 代码编辑器：Windsurf（内置 Cascade AI 助手）或 VS Code + Go 扩展。
4. GOethrum 项目脚手架（实训 1 已完成 block.go、proofofwork.go、merkle_tree.go、blockchain.go）。
5. 终端工具：PowerShell 或 CMD。

## 四、实训方法与步骤

### 1. 实现钱包核心（wallet.go）

**1.1 打开 `wallet.go`**，阅读已保留的结构体和常量：
```go
const version = byte(0x00)         // 地址版本号前缀
const addressChecksumLen = 4       // 校验和长度

type Wallet struct {
    PrivateKey ecdsa.PrivateKey
    PublicKey  []byte
}
```

**1.2 实现 `NewWallet`**（已作为示例保留，无需修改）。阅读代码理解密钥对生成流程：
- `ecdsa.GenerateKey(elliptic.P256(), rand.Reader)` 生成私钥
- 公钥由私钥的 X、Y 坐标拼接而成

**1.3 找到 `GetAddress` 函数的 TODO**，在 Cascade 中输入：
```
请实现 wallet.go 的 GetAddress 方法，地址生成流程：
1. HashPubKey(w.PublicKey) 对公钥做 SHA256+RIPEMD160
2. 在前面加版本号 version (0x00)
3. 计算校验和：对 versionedPayload 做两次 SHA256，取前4字节
4. 拼接 versionedPayload + checksum
5. Base58Encode 编码为最终地址
返回 []byte 类型的地址。
```

**1.4 实现 `HashPubKey`**：对公钥依次做 SHA-256 和 RIPEMD-160 哈希。在 Cascade 中输入：
```
实现 HashPubKey(pubKey []byte) []byte：
sha256.Sum256(pubKey) → ripemd160.New().Write → Sum(nil)
需要 import "golang.org/x/crypto/ripemd160"
```

**1.5 实现 `ValidateAddress`**：Base58 解码后检查校验和是否匹配。

**1.6 实现 `GetPrivateKeyHex`**：将私钥 D 值转为 `0x` 前缀的十六进制字符串（Chrome 钱包导入时使用）。

**1.7 编译检查**：
```bash
go build ./...
```

### 2. 实现钱包集合管理（wallets.go）

**2.1 打开 `wallets.go`**，阅读已保留的结构体和示例函数（NewWallets、GetAddresses、GetWallet、LoadFromFile 已实现）。

**2.2 找到 TODO 函数**，依次实现：

- **`CreateWallet`**：在 Cascade 中输入：
```
实现 CreateWallet() string：
1. 调用 NewWallet() 创建新钱包
2. 将钱包存入 ws.Wallets map，key 为 string(wallet.GetAddress())
3. 返回地址字符串
```

- **`ImportWallet`**：从十六进制私钥字符串导入钱包，用 `crypto/ecdsa` 和 P256 曲线还原密钥对。

- **`SaveToFile`**：使用 `encoding/gob` 将 Wallets map 序列化写入文件 `wallet_%s.dat`。注意：gob 编码 `ecdsa.PrivateKey` 前需要注册椭圆曲线类型 `gob.Register(elliptic.P256())`。

- **`GetPrivateKeyHex`**：根据地址查找钱包，调用 wallet.GetPrivateKeyHex()。

**2.3 验证钱包创建**：
```bash
set NODE_ID=3000
go build -o GOethrum.exe .
GOethrum.exe createwallet
# 预期输出: 新钱包地址: 1XXXX...（Base58 格式，以 1 开头）
GOethrum.exe createwallet
# 再创建第二个钱包
GOethrum.exe listaddresses
# 预期输出: 两个钱包地址
```

记录两个钱包地址，后续步骤中分别作为 Alice 和 Bob 使用。

### 3. 实现交易结构（transaction.go）

**3.1 打开 `transaction.go`**，阅读已保留的结构体定义：
```go
type TXInput struct {
    Txid      []byte  // 引用的前序交易 ID
    Vout      int     // 引用的输出索引
    Signature []byte  // ECDSA 签名
    PubKey    []byte  // 发送方公钥
}

type TXOutput struct {
    Value      int    // 金额
    PubKeyHash []byte // 锁定脚本（接收方公钥哈希）
}

type Transaction struct {
    ID   []byte
    Vin  []TXInput
    Vout []TXOutput
}
```

理解 UTXO 模型：每个 TXInput 引用某个前序交易的某个输出（Txid + Vout），表示"花掉"那个输出。每个 TXOutput 锁定一定金额给某个公钥哈希。

**3.2 已保留的示例函数**（阅读理解，无需修改）：
- `NewCoinbaseTX`：矿工奖励交易，输入为空（无需引用前序输出），输出 50 币给矿工地址
- `IsCoinbase`：判断是否为 coinbase 交易
- `Serialize` / `Hash` / `TrimmedCopy` / `String`：辅助函数

**3.3 实现 `NewUTXOTransaction`**——这是转账核心。在 Cascade 中输入：
```
实现 NewUTXOTransaction(wallet *Wallet, to string, amount int, UTXOSet *UTXOSet) *Transaction：
1. 调用 UTXOSet.FindSpendableOutputs(pubKeyHash, amount) 找到足够金额的 UTXO
2. 如果累计金额 < amount，报错 "余额不足"
3. 构建 TXInput 列表：每个可花费输出对应一个输入
4. 构建 TXOutput 列表：一个给接收方 (amount)，如果有找零则再加一个给发送方
5. 计算交易 ID（Hash）
6. 调用 bc.SignTransaction 对交易签名
7. 返回交易
```

**3.4 实现 `Sign` 和 `Verify`**——数字签名核心。在 Cascade 中输入：
```
实现 Transaction 的 Sign(privKey ecdsa.PrivateKey, prevTXs map[string]Transaction)：
1. 如果是 coinbase 交易，直接返回（不需要签名）
2. 创建 TrimmedCopy（清空所有输入的 Signature 和 PubKey）
3. 遍历每个输入：
   a. 将该输入的 PubKey 设为引用的前序输出的 PubKeyHash
   b. 计算此时交易的哈希作为待签名数据
   c. 调用 ecdsa.Sign(rand.Reader, &privKey, txCopy.ID) 得到 r, s
   d. 将 r, s 拼接存入 Signature
   e. 清空该输入的 PubKey（为下一个输入签名做准备）

实现 Verify(prevTXs map[string]Transaction) bool：
1. 类似 Sign 的流程创建 TrimmedCopy
2. 遍历每个输入，从 Signature 拆出 r, s，从 PubKey 拆出 X, Y
3. 重建公钥，调用 ecdsa.Verify 验证
4. 任何一个输入验证失败则返回 false
```

**3.5 为 `Sign` 函数添加手写注释**，解释 TrimmedCopy 的作用：
```go
// 【手写】签名时不能把签名本身包含在待签名数据中（循环依赖）
// 所以用 TrimmedCopy 创建一份去掉了 Signature 和 PubKey 的副本
// 每个输入单独签名，签名时临时填入引用输出的 PubKeyHash
```

### 4. 实现 UTXO 集（utxo_set.go）

**4.1 打开 `utxo_set.go`**，阅读已保留的结构体和示例函数（Reindex、CountTransactions 已实现）。

**4.2 实现 `FindSpendableOutputs`**。在 Cascade 中输入：
```
实现 FindSpendableOutputs(pubKeyHash []byte, amount int) (int, map[string][]int)：
遍历 UTXO Bucket，找到锁定给 pubKeyHash 的输出，
累加金额直到 >= amount，返回累计金额和 {txID: [outputIndex]} 映射。
```

**4.3 实现 `FindUTXO`**：遍历 UTXO Bucket，返回锁定给指定 pubKeyHash 的所有输出。

**4.4 实现 `Update`**：新区块挖出后，从 UTXO 集中删除被花费的输出，添加新产生的输出。在 Cascade 中输入：
```
实现 Update(block *Block)：
遍历区块中的每笔交易：
1. 如果不是 coinbase：遍历输入，从 UTXO Bucket 中删除被引用的输出
2. 遍历输出，将新输出添加到 UTXO Bucket
```

### 5. 实现 CLI 命令并完成转账验证

**5.1 打开 `cli.go`**，找到 TODO-1（第 2 课命令）。依次实现：

- **`createWallet`**：在 Cascade 中输入：
```
实现 cli.createWallet(nodeID)：
调用 NewWallets(nodeID) → CreateWallet() → SaveToFile(nodeID)
打印 "新钱包地址: %s"
```

- **`listAddresses`**：获取所有地址并逐行打印。
- **`getBalance`**：ValidateAddress → NewBlockchain → UTXOSet.FindUTXO → 累加并打印。
- **`send`**：创建交易 → 如果 `-mine` 则本地挖矿（MineBlock），否则通过网络广播（sendTx）。
- **`reindexUTXO`**：调用 UTXOSet.Reindex 并打印交易数。

**5.2 编译并运行完整转账流程**：
```bash
go build -o GOethrum.exe .
set NODE_ID=3000

# 如果之前有数据库，先清理
del blockchain_3000.db

# 创建两个钱包
GOethrum.exe createwallet
# 输出: 新钱包地址: 1AAA...  (记为 Alice)
GOethrum.exe createwallet
# 输出: 新钱包地址: 1BBB...  (记为 Bob)

# 用 Alice 地址创建区块链（Alice 获得 50 币创世奖励）
GOethrum.exe createblockchain -address 1AAA...
# 输出: 区块链创建成功!

# 查询余额
GOethrum.exe getbalance -address 1AAA...
# 预期输出: 地址 1AAA... 的余额: 50

GOethrum.exe getbalance -address 1BBB...
# 预期输出: 地址 1BBB... 的余额: 0

# Alice 转 10 币给 Bob（-mine 表示本地立即挖矿打包）
GOethrum.exe send -from 1AAA... -to 1BBB... -amount 10 -mine
# 预期输出: 交易发送成功!

# 再次查询余额
GOethrum.exe getbalance -address 1AAA...
# 预期输出: 地址 1AAA... 的余额: 90（50创世 - 10转账 + 50挖矿奖励 = 90）

GOethrum.exe getbalance -address 1BBB...
# 预期输出: 地址 1BBB... 的余额: 10
```

**注意**：Alice 余额是 90 而非 40，因为 `-mine` 模式下 Alice 同时是矿工，获得了额外的 50 币挖矿奖励。

**5.3 继续发起第二笔转账**，验证 UTXO 的"找零"机制：
```bash
GOethrum.exe send -from 1AAA... -to 1BBB... -amount 15 -mine
GOethrum.exe getbalance -address 1AAA...
# 预期: 90 - 15 + 50 = 125
GOethrum.exe getbalance -address 1BBB...
# 预期: 10 + 15 = 25
```

**5.4 验证 UTXO 重建**：
```bash
GOethrum.exe reindexutxo
# 预期输出: UTXO 集合重建完成，共 X 笔交易

# 重建后余额应与之前一致
GOethrum.exe getbalance -address 1AAA...
GOethrum.exe getbalance -address 1BBB...
```

**5.5 打印区块链查看交易详情**：
```bash
GOethrum.exe printchain
```

观察输出：每个区块包含交易列表，coinbase 交易的输入为空（Txid 全零），普通交易的输入引用了前序交易 ID 和输出索引。

### 6. 记录实验数据

将以下信息填入实训记录表：

| 操作 | Alice 余额 | Bob 余额 | 说明 |
|------|-----------|----------|------|
| 创世区块 | 50 | 0 | Alice 获得 coinbase 奖励 |
| 转账 10 给 Bob（-mine） | | | Alice 是矿工 |
| 转账 15 给 Bob（-mine） | | | 第二笔转账 |
| reindexutxo 后 | | | 应与上一行一致 |

## 五、实训结果与分析

1. 记录创建的两个钱包地址（完整 Base58 格式），说明地址以 `1` 开头的原因（版本号 0x00 经 Base58 编码后的结果）。
2. 记录每笔转账前后的余额变化表（步骤 6），解释 `-mine` 模式下 Alice 余额增加 50 的原因。
3. 粘贴 `printchain` 输出中一笔普通转账交易的内容，标注 TXInput 的 Txid/Vout 引用了哪个前序交易，TXOutput 的金额和接收方分别是什么。
4. 粘贴 `Sign` 函数的完整代码及手写注释截图，解释 TrimmedCopy 的必要性。
5. 回答：如果 Alice 有 50 币，转 10 给 Bob，这笔交易会产生几个 TXOutput？分别是什么？（答：2个——10 币给 Bob，40 币找零给 Alice）

## 六、实训注意事项

1. 钱包文件 `wallet_3000.dat` 存储了所有私钥。删除此文件意味着永久丢失钱包，无法再签名交易。如需重新开始，必须同时删除 `blockchain_3000.db` 和 `wallet_3000.dat`。
2. `send` 命令的 `-from` 地址必须是本地钱包中存在的地址（因为需要私钥签名）。如果使用不存在的地址，会报错"地址无效"或"未找到钱包"。
3. `-mine` 参数表示本地立即挖矿打包交易。如果不加 `-mine`，交易会通过网络广播（需要第 3 课的 P2P 网络支持）。本次实训请始终使用 `-mine`。
4. gob 编码 `ecdsa.PrivateKey` 时必须先注册椭圆曲线类型：`gob.Register(elliptic.P256())`，否则反序列化时会 panic。
5. 如果转账后余额计算不符预期，先运行 `reindexutxo` 重建 UTXO 集，再查询余额。UTXO 集是缓存，可能在异常退出后不一致。

## 总结与思考

1. UTXO 模型中不存在"账户余额"这个概念，那余额是如何计算出来的？如果某个地址有 100 笔 UTXO，查询余额的时间复杂度是多少？UTXOSet 是如何优化的？
2. 为什么签名时需要用 TrimmedCopy 而不能直接对原始交易签名？如果把签名后的数据也包含在待签名内容中，会出现什么问题？
3. UTXO 模型 vs 账户模型：比特币使用 UTXO，以太坊使用账户模型。从隐私性、并行处理、编程复杂度三个角度比较两者的优缺点。
