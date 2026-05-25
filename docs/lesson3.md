# 实训3 P2P网络与区块同步实训

**实训项目名称：** P2P网络与区块同步——AI辅助实现去中心化通信

**实训项目学时：** 2学时

## 一、实训目的与原理

1. 理解 P2P 网络的基本拓扑：每个节点既是客户端又是服务端，通过 TCP 连接互相通信，无需中心服务器。
2. 掌握区块链网络消息协议设计：消息由 12 字节命令名 + gob 编码的 payload 组成，共 7 种消息类型（version、getblocks、inv、getdata、block、tx、addr）。
3. 理解区块同步的完整流程：version 握手交换链高度 → 链短的一方发送 getblocks → 收到 inv 哈希清单 → 逐个 getdata 请求区块 → 接收 block 添加到链上。
4. 理解交易池（mempool）的作用：交易先进入内存池，矿工节点积累足够交易后统一打包挖矿，避免每笔交易都触发一次挖矿。
5. 掌握 JSON-RPC 2.0 协议的实现：为区块链节点提供与以太坊兼容的 RPC 接口（eth_getBalance、eth_accounts、eth_sendTransaction 等），供外部工具（如 Chrome 钱包）调用。
6. 能够使用多终端模拟多节点网络，验证区块广播和交易同步。

## 二、实训内容

1. 借助 AI 实现 `network.go`：消息结构体定义（verzion、block、tx、inv 等）、commandToBytes/bytesToCommand 命令编解码、sendData TCP 发送、StartServer TCP 监听。
2. 借助 AI 实现消息处理函数：handleVersion 版本握手、handleGetBlocks/handleInv/handleGetData 区块请求链、handleBlock 接收区块、handleTx 接收交易与矿工打包。
3. 借助 AI 实现 `jsonrpc.go`：JSON-RPC 2.0 HTTP 服务器、请求路由、eth_accounts/eth_getBalance/eth_sendTransaction/personal_newAccount/personal_importRawKey/eth_getBlockByNumber 等 RPC 方法。
4. 实现 `cli.go` 中 `startnode` 命令，编译运行并通过多终端测试节点同步。

## 三、实训材料与仪器设备

1. 操作系统：Windows 10/11（64位）。
2. Go 语言环境（Go 1.21 及以上），已完成实训 1 和实训 2 的项目编译。
3. 代码编辑器：Windsurf（内置 Cascade AI 助手）或 VS Code + Go 扩展。
4. GOethrum 项目脚手架（实训 1、2 已完成核心层和交易层）。
5. 终端工具：需要 **至少 3 个独立终端窗口**（PowerShell 或 CMD），用于模拟多节点。
6. curl 命令行工具（Windows 10/11 自带），用于测试 JSON-RPC 接口。

## 四、实训方法与步骤

### 1. 实现网络消息编解码（network.go 上半部分）

**1.1 打开 `network.go`**，阅读已保留的常量、消息结构体和工具函数：
```go
const protocol = "tcp"
const nodeVersion = 1
const commandLength = 12

var knownNodes = []string{"localhost:3000"}  // 中心节点
var blocksInTransit = [][]byte{}              // 待下载的区块哈希
var mempool = map[string]Transaction{}        // 交易池
```

已保留为示例的函数（阅读理解，无需修改）：
- `commandToBytes` / `bytesToCommand`：命令名与 12 字节互转
- `sendData`：TCP 连接并发送数据
- `sendVersion` / `sendGetBlocks` / `sendInv` / `sendGetData` / `sendBlock` / `sendTx` / `sendAddr`：各类消息发送函数

**1.2 理解消息格式**：每条消息 = `commandToBytes("version")` (12字节) + gob编码的payload。接收方先读取前 12 字节判断消息类型，再 gob 解码后续数据。

### 2. 实现消息处理函数（network.go 下半部分）

**2.1 实现 `StartServer`**——TCP 服务器入口。在 Cascade 中输入：
```
实现 StartServer(nodeID, minerAddress string)：
1. 设置全局变量 nodeAddress = "localhost:" + nodeID
2. net.Listen("tcp", nodeAddress) 开始监听
3. defer ln.Close()
4. 打开区块链 bc = NewBlockchain(nodeID)
5. 如果不是中心节点(3000)，向中心节点发送 sendVersion
6. 循环 Accept 连接，每个连接用 go handleConnection 处理
```

**2.2 实现 `handleConnection`**：读取连接数据 → 提取命令名 → 分派到对应 handle 函数。在 Cascade 中输入：
```
实现 handleConnection(conn net.Conn, bc *Blockchain)：
1. ioutil.ReadAll(conn) 读取全部数据
2. bytesToCommand(request[:commandLength]) 提取命令
3. switch command 分派: "version"→handleVersion, "getblocks"→handleGetBlocks,
   "inv"→handleInv, "getdata"→handleGetData, "block"→handleBlock,
   "tx"→handleTx, "addr"→handleAddr
```

**2.3 实现 `handleVersion`**——版本握手核心。在 Cascade 中输入：
```
实现 handleVersion(request []byte, bc *Blockchain)：
1. gob 解码得到 verzion{AddrFrom, Version, BestHeight}
2. myBestHeight = bc.GetBestHeight()
3. if myBestHeight < payload.BestHeight → sendGetBlocks(payload.AddrFrom)
   else if myBestHeight > payload.BestHeight → sendVersion(payload.AddrFrom, bc)
4. 如果 payload.AddrFrom 不在 knownNodes 中，添加之
```

**2.4 实现其余 handle 函数**，每个函数用 AI 辅助：

- **`handleGetBlocks`**：收到请求后，调用 `bc.GetBlockHashes()` 获取所有区块哈希，用 `sendInv` 返回。

- **`handleInv`**：收到哈希清单后，将第一个哈希通过 `sendGetData` 请求，其余存入 `blocksInTransit` 待后续请求。

- **`handleGetData`**：收到请求后，从本地区块链取出对应区块，用 `sendBlock` 发送。

- **`handleBlock`**：收到区块后，添加到本地链（`bc.AddBlock`），如果 `blocksInTransit` 中还有待下载的哈希，继续 `sendGetData`。全部下载完成后，更新 UTXO 集。

- **`handleTx`**：收到交易后，加入 mempool。如果当前节点是矿工且 mempool >= 2 笔交易，则验证交易、添加 coinbase、挖矿、广播新区块、清空 mempool。

**2.5 为 `handleVersion` 添加手写注释**：
```go
// 【手写】版本握手是节点通信的第一步
// 双方交换各自链的高度，链短的一方主动请求同步
// 这就是"最长链规则"的实现：总是信任最长的链
```

### 3. 实现 JSON-RPC 服务（jsonrpc.go）

**3.1 打开 `jsonrpc.go`**，阅读已保留的结构体和示例函数：
```go
type JSONRPCRequest struct {
    Jsonrpc string        `json:"jsonrpc"`
    Method  string        `json:"method"`
    Params  []interface{} `json:"params"`
    ID      interface{}   `json:"id"`
}

type JSONRPCResponse struct {
    Jsonrpc string      `json:"jsonrpc"`
    Result  interface{} `json:"result,omitempty"`
    Error   interface{} `json:"error,omitempty"`
    ID      interface{} `json:"id"`
}
```

已保留为示例的函数：`StartJSONRPC`（HTTP 服务器启动）和 `rpcGetAccounts`（返回所有钱包地址）。

**3.2 实现 `handleRPCMethod`**——RPC 路由。在 Cascade 中输入：
```
实现 handleRPCMethod：
读取 HTTP body → JSON 解码为 JSONRPCRequest → 根据 Method 分派：
- "eth_accounts" → rpcGetAccounts
- "eth_getBalance" → rpcGetBalance
- "eth_sendTransaction" → handleSendTransaction
- "personal_importRawKey" → rpcImportRawKey
- "personal_newAccount" → rpcNewAccount
- "eth_getBlockByNumber" → handleGetBlockByNumber
- 其他 → 返回 "method not found" 错误
设置 CORS 头（Access-Control-Allow-Origin: *）支持跨域请求。
```

**3.3 依次实现各 RPC 方法**：
- **`rpcGetBalance`**：从 params[0] 获取地址 → UTXOSet.FindUTXO → 累加 → 返回十六进制余额字符串。
- **`handleSendTransaction`**：从 params[0] 提取 from/to/value → 创建交易 → 挖矿 → 返回区块哈希。
- **`rpcImportRawKey`**：从 params 获取私钥和密码 → wallets.ImportWallet → 返回地址。
- **`rpcNewAccount`**：创建新钱包 → 返回地址。
- **`handleGetBlockByNumber`**：按区块号查询区块信息 → 返回 JSON。

### 4. 实现 CLI 命令并编译

**4.1 打开 `cli.go`**，找到 TODO-3（startNode）。在 Cascade 中输入：
```
实现 cli.startNode(nodeID, minerAddress string)：
1. 打印 "启动节点 %s"
2. 如果 minerAddress 不为空，ValidateAddress 验证，打印 "挖矿模式已开启"
3. 调用 StartServer(nodeID, minerAddress)
```

**4.2 编译**：
```bash
go build -o GOethrum.exe .
```

### 5. 多节点测试——区块同步

**以下操作需要 3 个独立终端窗口，请提前全部打开。**

**5.1 终端 1——中心节点（端口 3000）**：
```bash
set NODE_ID=3000

# 如果之前有数据，先清理
del blockchain_3000.db
del wallet_3000.dat

# 创建钱包和区块链
GOethrum.exe createwallet
# 记录地址为 CenterAddr
GOethrum.exe createblockchain -address CenterAddr
GOethrum.exe printchain
# 确认创世区块存在，高度=0

# 启动中心节点（不挖矿）
GOethrum.exe startnode
# 预期输出: 启动节点 3000
# 终端保持运行，不要关闭
```

**5.2 终端 2——矿工节点（端口 3001）**：
```bash
set NODE_ID=3001

# 复制中心节点的区块链数据
copy blockchain_3000.db blockchain_3001.db

# 创建矿工钱包
GOethrum.exe createwallet
# 记录地址为 MinerAddr

# 启动矿工节点
GOethrum.exe startnode -miner MinerAddr
# 预期: 节点启动后自动向中心节点发送 version 消息
# 终端1 应打印 "收到命令: version"
```

**5.3 终端 3——发起交易**：
```bash
set NODE_ID=3000

# 创建接收方钱包
GOethrum.exe createwallet
# 记录地址为 BobAddr

# 发起交易（不加 -mine，通过网络广播）
GOethrum.exe send -from CenterAddr -to BobAddr -amount 5
```

**5.4 观察各终端输出**：
- **终端 1**（中心节点）：打印 "收到命令: tx"，转发交易到矿工节点
- **终端 2**（矿工节点）：收到交易加入 mempool。发起第二笔交易后（或 mempool 累积够），矿工自动挖矿，打印挖矿信息，广播新区块
- **终端 1**：收到新区块 "收到命令: block"，添加到链上

**5.5 验证同步结果**（在终端 3 中）：
```bash
set NODE_ID=3000
GOethrum.exe getbalance -address CenterAddr
GOethrum.exe getbalance -address BobAddr
GOethrum.exe getbalance -address MinerAddr
GOethrum.exe printchain
# 确认新区块已同步，余额正确
```

### 6. 测试 JSON-RPC 接口

**6.1** 重新启动节点（或在另一个终端中），确保 JSON-RPC 服务已启动（默认端口 8545）。

**6.2 用 curl 测试 eth_accounts**：
```bash
curl -X POST http://localhost:8545 -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"method\":\"eth_accounts\",\"params\":[],\"id\":1}"
```
预期返回：`{"jsonrpc":"2.0","result":["地址1","地址2",...],"id":1}`

**6.3 测试 eth_getBalance**：
```bash
curl -X POST http://localhost:8545 -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"method\":\"eth_getBalance\",\"params\":[\"CenterAddr\",\"latest\"],\"id\":2}"
```
预期返回：`{"jsonrpc":"2.0","result":"0x...","id":2}`（十六进制余额）

**6.4 测试 personal_newAccount**：
```bash
curl -X POST http://localhost:8545 -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"method\":\"personal_newAccount\",\"params\":[\"password123\"],\"id\":3}"
```
预期返回新创建的钱包地址。

**6.5 记录所有 curl 测试结果**。

## 五、实训结果与分析

1. 记录 3 个终端的完整输出日志（关键部分即可），标注每条 "收到命令: xxx" 对应消息协议的哪一步。
2. 画出实训过程中节点间消息交互的序列图：从终端 2 启动时的 version 握手，到终端 3 发起交易后的 tx 广播 → 矿工挖矿 → block 广播的完整流程。
3. 记录 curl 测试 JSON-RPC 的请求和响应，标注 JSON-RPC 2.0 协议的各字段含义（jsonrpc、method、params、id、result、error）。
4. 粘贴 `handleVersion` 函数的完整代码及手写注释截图。
5. 回答：如果矿工节点在挖矿过程中收到了更长的链，应该如何处理？（提示：放弃当前挖矿，切换到更长的链）

## 六、实训注意事项

1. 每个终端必须设置不同的 `NODE_ID`（如 3000、3001、3002），否则会端口冲突。`NODE_ID` 同时决定了 TCP 监听端口和数据库文件名。
2. 矿工节点启动前必须先复制中心节点的区块链文件（`copy blockchain_3000.db blockchain_3001.db`），否则两个节点从不同的创世块开始，无法同步。
3. 如果节点启动报错 "bind: address already in use"，说明上一次节点进程未完全退出。请关闭所有终端重新开始，或使用 `taskkill /F /IM GOethrum.exe` 强制终止。
4. 发起交易时不要加 `-mine` 参数，交易需要通过网络广播到矿工节点。如果加了 `-mine`，交易会在本地直接挖矿，不会经过 P2P 网络。
5. JSON-RPC 测试时注意 curl 在 Windows CMD 中的双引号转义：JSON 字符串中的双引号需要用 `\"` 转义。如使用 PowerShell，建议用单引号包裹外层。

## 总结与思考

1. 如果网络中有恶意节点发送虚假区块（哈希不满足 PoW 目标值），接收方节点应如何防御？请描述验证流程。
2. 当前实现中，交易池 mempool 积累到 2 笔以上才触发挖矿。如果改为每笔交易立即挖矿，会出现什么问题？从出块频率和区块大小两个角度分析。
3. JSON-RPC 2.0 协议为什么要在请求和响应中都包含 `id` 字段？如果客户端同时发送多个请求，`id` 的作用是什么？
