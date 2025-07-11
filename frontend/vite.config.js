import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vitejs.dev/config/
export default defineConfig({
    plugins: [vue()],
    resolve: {
        alias: {
            '@': '/src',
        },
    },
    server: {
        host: '0.0.0.0',
        port: 6001,
        proxy: {
            '/api': {
                target: 'http://127.0.0.1:10000', // 需要将请求代理到的目标地址
                changeOrigin: true,
                rewrite: (path) => path.replace(/^\/api/, ''), // 将请求路径中的 '/api' 替换为空字符串
            },
            '/ws': {
                target: 'http://127.0.0.1:10003',
                ws: true,
                changeOrigin: true,
                logLevel: 'debug',
                pathRewrite: {
                    '^/ws': '',
                },
            },
        }
    }
})
