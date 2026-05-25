// content.js — Content Script，桥接网页(inject.js) 和 Background Service Worker
// 在 content script 上下文运行，可以访问 chrome.runtime API

// 1. 注入 inject.js 到页面上下文
const script = document.createElement('script');
script.src = chrome.runtime.getURL('inject.js');
script.onload = () => script.remove();
(document.head || document.documentElement).appendChild(script);

// 2. 监听页面发来的请求（来自 inject.js 的 postMessage）
window.addEventListener('message', (event) => {
    if (event.source !== window) return;
    if (event.data && event.data.type === 'GOETHRUM_REQUEST') {
        const { id, method, params } = event.data;

        // 转发给 background service worker
        chrome.runtime.sendMessage(
            { type: 'RPC_REQUEST', id, method, params },
            (response) => {
                if (chrome.runtime.lastError) {
                    window.postMessage({
                        type: 'GOETHRUM_RESPONSE',
                        id: id,
                        error: '钱包扩展未响应，请检查是否已启用'
                    }, '*');
                    return;
                }
                window.postMessage({
                    type: 'GOETHRUM_RESPONSE',
                    id: response.id,
                    result: response.result,
                    error: response.error
                }, '*');
            }
        );
    }
});

// 3. 监听 background 推送的账户变更
chrome.runtime.onMessage.addListener((message) => {
    if (message.type === 'ACCOUNTS_CHANGED') {
        window.postMessage({
            type: 'GOETHRUM_ACCOUNTS_CHANGED',
            accounts: message.accounts
        }, '*');
    }
});

console.log('[GOethrum Wallet] Content script 已加载');
