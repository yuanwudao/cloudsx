<template>
    <div class="terminal-container">
        <div :id="terminalId"></div>
    </div>
</template>

<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue';
import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { WebLinksAddon } from 'xterm-addon-web-links';
import Cookies from 'js-cookie';
import 'xterm/css/xterm.css';

const terminalId = ref(`terminal-${Math.random().toString(36).substr(2, 9)}`);

onMounted(() => {
    const term = new Terminal({
        cols: 80,
        rows: 24,
        fontFamily: 'Consolas, "Courier New", monospace',
        fontSize: 14,
        fontWeight: 'normal',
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

    const fitAddon = new FitAddon();
    const webLinksAddon = new WebLinksAddon();

    term.loadAddon(fitAddon);
    term.loadAddon(webLinksAddon);

    const terminalElement = document.getElementById(terminalId.value);
    term.open(terminalElement);
    term.focus();
    fitAddon.fit();

    const token = Cookies.get('Authorization') || '';
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const socket = new WebSocket(wsProtocol + '//' + window.location.host + '/api/ws/terminal?token=' + encodeURIComponent(token));

    socket.addEventListener('open', () => {
        term.write('\x1b[32m连接成功！\x1b[0m\r\n');
    });

    socket.addEventListener('message', (event) => {
        if (event.data instanceof Blob) {
            const reader = new FileReader();
            reader.onload = function(e) {
                const buffer = new Uint8Array(e.target.result);
                term.write(buffer);
            };
            reader.readAsArrayBuffer(event.data);
        } else {
            term.write(event.data);
        }
    });

    socket.addEventListener('close', () => {
        term.write('\x1b[31m连接已关闭\x1b[0m\r\n');
    });

    socket.addEventListener('error', (error) => {
        term.write(`\x1b[31mWebSocket 错误: ${error.message}\x1b[0m\r\n`);
    });

    term.onData((data) => {
        if (socket.readyState === WebSocket.OPEN) {
        socket.send(data);
        }
    });

    window.addEventListener('resize', () => {
        fitAddon.fit();
    });

    onBeforeUnmount(() => {
        term.dispose();
        fitAddon.dispose();
        webLinksAddon.dispose();
        
        if (socket.readyState === WebSocket.OPEN) {
            socket.close();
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
}

#terminal {
    flex: 1;
    width: 100%;
}
</style>