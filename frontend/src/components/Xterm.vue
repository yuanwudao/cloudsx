<template>
    <div class="terminal-container" :id="containerId">
        <div class="terminal-instance" :id="terminalId"></div>
        <div v-if="connecting" class="reconnect-overlay">
            <span class="reconnect-hint status-info">正在连接...</span>
        </div>
        <div v-if="disconnected && !connecting" class="reconnect-overlay">
            <span class="reconnect-hint">连接已断开</span>
            <button class="reconnect-btn" @click="connect">重新连接</button>
        </div>
    </div>
</template>

<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue';
import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { WebLinksAddon } from 'xterm-addon-web-links';
import { SearchAddon } from 'xterm-addon-search';
import { ElMessageBox } from 'element-plus';
import 'xterm/css/xterm.css';

const uid = Math.random().toString(36).substr(2, 9);
const terminalId = ref(`terminal-${uid}`);
const containerId = ref(`terminal-container-${uid}`);
const disconnected = ref(false);
const connecting = ref(false);

let term, fitAddon, webLinksAddon, searchAddon, socket, reconnectTimer;
let reconnectAttempts = 0;
let destroyed = false;
const maxReconnectAttempts = 3;

function sendResize() {
    if (socket && socket.readyState === WebSocket.OPEN && term) {
        socket.send(JSON.stringify({
            type: 'resize',
            cols: term.cols,
            rows: term.rows
        }));
    }
}

function connect() {
    if (socket) {
        socket.close();
        socket = null;
    }
    if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
    }

    disconnected.value = false;
    connecting.value = true;

    const match = document.cookie.match(/Authorization=([^;]+)/);
    const token = match ? decodeURIComponent(match[1]) : '';
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    socket = new WebSocket(wsProtocol + '//' + window.location.host + '/api/ws/terminal?token=' + encodeURIComponent(token));

    socket.addEventListener('open', () => {
        connecting.value = false;
        reconnectAttempts = 0;
        term.write('\x1b[32m连接成功！\x1b[0m\r\n');
        sendResize();
    });

    socket.addEventListener('message', (event) => {
        if (event.data instanceof Blob) {
            const reader = new FileReader();
            reader.onload = function(e) {
                term.write(new Uint8Array(e.target.result));
            };
            reader.readAsArrayBuffer(event.data);
        } else {
            term.write(event.data);
        }
    });

    socket.addEventListener('close', () => {
        connecting.value = false;
        term.write('\x1b[31m连接已关闭\x1b[0m\r\n');
        if (destroyed) return;
        if (reconnectAttempts < maxReconnectAttempts) {
            const delay = Math.pow(2, reconnectAttempts) * 1000;
            reconnectAttempts++;
            term.write(`\x1b[33m${delay / 1000}s 后自动重连 (${reconnectAttempts}/${maxReconnectAttempts})...\x1b[0m\r\n`);
            reconnectTimer = setTimeout(() => connect(), delay);
        } else {
            disconnected.value = true;
        }
    });

    socket.addEventListener('error', () => {
        connecting.value = false;
        term.write('\x1b[31mWebSocket 连接错误\x1b[0m\r\n');
    });
}

onMounted(() => {
    term = new Terminal({
        fontFamily: 'Consolas, "Courier New", monospace',
        fontSize: 14,
        theme: {
            background: '#000000',
            foreground: '#ffffff'
        },
        convertEol: true,
        scrollback: 1000,
        tabStopWidth: 8,
        bellStyle: 'sound',
        cursorBlink: true,
    });

    fitAddon = new FitAddon();
    webLinksAddon = new WebLinksAddon();
    searchAddon = new SearchAddon();
    term.loadAddon(fitAddon);
    term.loadAddon(webLinksAddon);
    term.loadAddon(searchAddon);

    const terminalElement = document.getElementById(terminalId.value);
    term.open(terminalElement);
    term.focus();
    fitAddon.fit();

    terminalElement.addEventListener('paste', (e) => {
        const text = (e.clipboardData || window.clipboardData).getData('text');
        if (text && text.includes('\n')) {
            e.preventDefault();
            e.stopPropagation();
            ElMessageBox.confirm(
                `检测到多行粘贴（${text.split('\n').filter(l => l.trim()).length} 行内容），确定要粘贴吗？`,
                '粘贴确认',
                { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
            ).then(() => {
                term.paste(text);
            }).catch(() => {});
        }
    });

    term.onResize(() => {
        sendResize();
    });

    term.onData((data) => {
        if (socket && socket.readyState === WebSocket.OPEN) {
            socket.send(data);
        }
    });

    const onWindowResize = () => {
        fitAddon.fit();
    };
    window.addEventListener('resize', onWindowResize);

    connect();

    onBeforeUnmount(() => {
        destroyed = true;
        window.removeEventListener('resize', onWindowResize);
        if (reconnectTimer) clearTimeout(reconnectTimer);
        term.dispose();
        fitAddon.dispose();
        webLinksAddon.dispose();
        searchAddon.dispose();
        if (socket) {
            socket.close();
            socket = null;
        }
    });
});
</script>

<style scoped>
.terminal-container {
    width: 100%;
    height: calc(100vh - 220px);
    display: flex;
    flex-direction: column;
    background-color: #000;
    padding: 10px;
    position: relative;
}

.terminal-instance {
    flex: 1;
    width: 100%;
}

.reconnect-overlay {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
    background: rgba(0,0,0,0.85);
    padding: 24px 32px;
    border-radius: 8px;
    border: 1px solid #555;
    z-index: 10;
}

.reconnect-hint {
    color: #f56c6c;
    font-size: 14px;
}

.status-info {
    color: #e6a23c;
}

.reconnect-btn {
    padding: 6px 24px;
    background: #409eff;
    color: #fff;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-size: 13px;
}

.reconnect-btn:hover {
    background: #337ecc;
}
</style>
