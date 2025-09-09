import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src')
    }
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8092',
        changeOrigin: true,
        // 不需要重写路径，因为后端路由就是 /api/xxx
      },
      '/ws': {
        target: 'ws://localhost:8092',
        ws: true,
        changeOrigin: true
      }
    }
  }
})
