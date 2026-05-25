// background.js — Service Worker，处理来自 content script 的 RPC 请求
// 可访问 chrome.storage，连接 GOethrum 节点

const RPC_URL = 'http://localhost:8545';
const API_URL = 'http://localhost:8080';

// 已授权连接的 tab
const authorizedTabs = new Set();

// 处理来自 content script 的消息
chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
    if (message.type !== 'RPC_REQUEST') return false;

    const { id, method, params } = message;

    handleRequest(method, params, sender)
        .then(result => sendResponse({ id, result, error: null }))
        .catch(err => sendResponse({ id, result: null, error: err.message }));

    return true; // 异步响应
});

async function handleRequest(method, params, sender) {
    switch (method) {
        case 'eth_requestAccounts':
            return await requestAccounts(sender);

        case 'eth_accounts':
            return await getAccounts();

        case 'eth_getBalance':
            return await rpcCall('eth_getBalance', params);

        case 'eth_sendTransaction':
            return await rpcCall('eth_sendTransaction', params);

        case 'eth_blockNumber':
            return await rpcCall('eth_blockNumber', params);

        case 'eth_chainId':
            return '0x539'; // 1337

        case 'net_version':
            return '1337';

        default:
            // 其他方法直接转发给节点
            return await rpcCall(method, params);
    }
}

// eth_requestAccounts — 核心：弹出钱包让用户授权
async function requestAccounts(sender) {
    const accounts = await getAccounts();

    if (accounts.length === 0) {
        // 没有账户，打开钱包弹窗让用户创建/导入
        chrome.action.openPopup && chrome.action.openPopup();
        throw new Error('钱包中暂无账户，请先在钱包中创建或导入账户');
    }

    // 弹出确认通知
    const tabId = sender.tab ? sender.tab.id : null;
    if (tabId && !authorizedTabs.has(tabId)) {
        authorizedTabs.add(tabId);

        // 显示连接成功的徽章
        chrome.action.setBadgeText({ text: '✓', tabId });
        chrome.action.setBadgeBackgroundColor({ color: '#4ade80', tabId });
        setTimeout(() => {
            chrome.action.setBadgeText({ text: '', tabId });
        }, 3000);
    }

    return accounts;
}

// 从 chrome.storage 获取账户列表
async function getAccounts() {
    return new Promise((resolve) => {
        chrome.storage.local.get(['walletData'], (data) => {
            if (!data.walletData || !data.walletData.accounts) {
                resolve([]);
                return;
            }
            const addresses = data.walletData.accounts.map(a => a.address);
            resolve(addresses);
        });
    });
}

// 转发 JSON-RPC 到 GOethrum 节点
let rpcId = 1;
async function rpcCall(method, params) {
    const res = await fetch(RPC_URL, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ jsonrpc: '2.0', method, params: params || [], id: rpcId++ })
    });
    const data = await res.json();
    if (data.error) throw new Error(data.error.message);
    return data.result;
}

// 监听 storage 变化，推送账户更新到所有页面
chrome.storage.onChanged.addListener((changes, area) => {
    if (area === 'local' && changes.walletData) {
        const newData = changes.walletData.newValue;
        const accounts = (newData && newData.accounts) ? newData.accounts.map(a => a.address) : [];

        // 通知所有活跃 tab
        chrome.tabs.query({}, (tabs) => {
            tabs.forEach(tab => {
                chrome.tabs.sendMessage(tab.id, {
                    type: 'ACCOUNTS_CHANGED',
                    accounts
                }).catch(() => {});
            });
        });
    }
});

console.log('[GOethrum Wallet] Background service worker 已启动');
