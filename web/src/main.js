import { createApp } from 'vue'
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './style.css'
import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'

const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)

const app = createApp(App)
app.use(pinia)
app.use(router)
app.use(ElementPlus)

// 全局token过期处理
window.addEventListener('tokenExpired', (event) => {
  console.log('全局token过期处理器触发:', event.detail)
  
  // 获取auth store
  const authStore = useAuthStore()
  
  // 执行登出操作
  authStore.handleTokenExpired()
  
  // 确保跳转到登录页面
  if (router.currentRoute.value.path !== '/login') {
    router.push('/login')
  }
})

app.mount('#app')
