import { defineStore } from 'pinia'
import { ref } from 'vue'
import { userApi } from '../api/chat.js'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('auth_token') || '')
  const user = ref(JSON.parse(localStorage.getItem('user') || 'null'))
  const isLoggedIn = ref(!!token.value)

  const login = (tokenValue, userData) => {
    // 处理字段映射，如果API返回avatar_url，映射为avatar
    const processedUserData = { ...userData }
    if (userData.avatar_url && !userData.avatar) {
      processedUserData.avatar = userData.avatar_url
    }
    
    console.log('保存登录信息:', { token: tokenValue, user: processedUserData })
    token.value = tokenValue
    user.value = processedUserData
    isLoggedIn.value = true
    localStorage.setItem('auth_token', tokenValue)
    localStorage.setItem('user', JSON.stringify(processedUserData))
  }

  const logout = () => {
    token.value = ''
    user.value = null
    isLoggedIn.value = false
    localStorage.removeItem('auth_token')
    localStorage.removeItem('user')
    localStorage.removeItem('logintoken')
    localStorage.removeItem('user_data')
    localStorage.removeItem('device_id')
    sessionStorage.clear()
  }

  // 处理token过期，强制退出登录
  const handleTokenExpired = () => {
    console.log('处理token过期，执行强制退出登录')
    logout()
    // 可以在这里添加额外的清理逻辑，比如断开WebSocket等
  }

  const setUser = (userData) => {
    // 处理字段映射，如果API返回avatar_url，映射为avatar
    const processedUserData = { ...userData }
    if (userData.avatar_url && !userData.avatar) {
      processedUserData.avatar = userData.avatar_url
    }
    
    user.value = processedUserData
    localStorage.setItem('user', JSON.stringify(processedUserData))
  }

  // 真实验证码发送
  const sendCode = async ({ phone_number, type }) => {
    try {
      const res = await userApi.sendVerificationCode({ phone_number, type })
      if (res && res.code === 0) {
        return { success: true }
      } else {
        return { success: false, message: res.message || '验证码发送失败' }
      }
    } catch (e) {
      const errorMessage = e.response?.data?.message || e.message || '网络错误'
      return { success: false, message: errorMessage }
    }
  }

  // 真实注册
  const register = async ({ nickname, phone_number, code, password }) => {
    try {
      const res = await userApi.register({ nickname, phone_number, code, password })
      console.log('API注册响应:', res)
      if (res && res.code === 0 && res.data?.token) {
        console.log('注册成功，准备保存token和用户信息')
        login(res.data.token, res.data.user)
        return { success: true }
      } else {
        console.log('注册失败，响应错误:', res)
        return { success: false, message: res.message || '注册失败' }
      }
    } catch (e) {
      console.error('注册异常:', e)
      const errorMessage = e.response?.data?.message || e.message || '网络错误'
      return { success: false, message: errorMessage }
    }
  }

  // 真实验证码登录
  const loginWithCode = async (phone, code) => {
    try {
      const res = await userApi.phoneLogin({ phone_number: phone, code })
      console.log('API验证码登录响应:', res)
      if (res && res.code === 0 && res.data?.token) {
        console.log('验证码登录成功，准备保存token和用户信息')
        login(res.data.token, res.data.user)
        return { success: true }
      } else {
        console.log('验证码登录失败，响应错误:', res)
        return { success: false, message: res.message || '登录失败' }
      }
    } catch (e) {
      console.error('验证码登录异常:', e)
      const errorMessage = e.response?.data?.message || e.message || '网络错误'
      return { success: false, message: errorMessage }
    }
  }

  // 真实密码登录
  const loginWithPassword = async (nickname, password) => {
    try {
      const res = await userApi.login({ nickname, password })
      console.log('API登录响应:', res)
      if (res && res.code === 0 && res.data?.token) {
        console.log('登录成功，准备保存token和用户信息')
        login(res.data.token, res.data.user)
        return { success: true }
      } else {
        console.log('登录失败，响应错误:', res)
        return { success: false, message: res.message || '登录失败' }
      }
    } catch (e) {
      console.error('登录异常:', e)
      const errorMessage = e.response?.data?.message || e.message || '网络错误'
      return { success: false, message: errorMessage }
    }
  }

  return {
    token,
    user,
    isLoggedIn,
    login,
    logout,
    setUser,
    handleTokenExpired,
    sendCode,
    register,
    loginWithCode,
    loginWithPassword
  }
}, {
  persist: true
})
