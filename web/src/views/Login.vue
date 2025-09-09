
<template>
  <div style="display: flex; align-items: center; justify-content: center; min-height: 100vh; padding: 20px;">
    <el-card class="box-card" style="max-width: 420px; width: 420px; height: 500px; padding: 20px;">
      <h2 style="text-align:center; font-size: 28px; font-weight: bold; margin-bottom: 32px; color: #2c3e50;">欢迎</h2>
      <div v-if="!showRegister">
        <el-tabs v-model="activeTab" stretch class="custom-tabs">
          <el-tab-pane label="手机号" name="phoneLogin">
            <el-form :model="phoneLoginForm" label-width="80px" status-icon class="login-form">
            <el-form-item label="手机号" prop="phone">
              <el-input v-model="phoneLoginForm.phone" placeholder="请输入手机号" clearable />
            </el-form-item>
            <el-form-item label="验证码" prop="code">
              <el-row gutter="10">
                <el-col :span="16">
                  <el-input v-model="phoneLoginForm.code" placeholder="请输入验证码" clearable />
                </el-col>
                <el-col :span="8">
                  <el-button type="primary" :disabled="!canSendCode || loading" @click="handleSendCode" style="width:100%">
                    {{ countdown > 0 ? `${countdown}s后重试` : '获取验证码' }}
                  </el-button>
                </el-col>
              </el-row>
            </el-form-item>
            <el-form-item style="display: flex; justify-content: center; margin-top: 24px;">
              <el-button type="primary" :loading="loading" :disabled="!canPhoneLogin" style="width:200px; height: 42px; font-size: 16px; border-radius: 21px;" @click="handlePhoneLogin">登录</el-button>
            </el-form-item>
            <el-form-item v-if="error">
              <el-alert :title="error" type="error" show-icon :closable="false" />
            </el-form-item>
          </el-form>
          <div style="text-align:center; margin-top:20px; color:#666; font-size:14px;">
            还没有账号？<a href="javascript:void(0);" @click="showRegister = true" style="color:#409EFF; text-decoration:none;">去注册</a>
          </div>
        </el-tab-pane>
        <el-tab-pane label="账号密码" name="passwordLogin">
          <el-form :model="passwordLoginForm" label-width="80px" status-icon class="login-form">
            <el-form-item label="帐号" prop="nickname">
              <el-input v-model="passwordLoginForm.nickname" placeholder="请输入帐号" clearable />
            </el-form-item>
            <el-form-item label="密码" prop="password">
              <el-input v-model="passwordLoginForm.password" type="password" show-password placeholder="请输入密码" clearable />
            </el-form-item>
            <el-form-item style="display: flex; justify-content: center; margin-top: 24px;">
              <el-button type="primary" :loading="loading" :disabled="!canPasswordLogin" style="width:200px; height: 42px; font-size: 16px; border-radius: 21px;" @click="handlePasswordLogin">登录</el-button>
            </el-form-item>
            <el-form-item v-if="error">
              <el-alert :title="error" type="error" show-icon :closable="false" />
            </el-form-item>
          </el-form>
          <div style="text-align:center; margin-top:20px; color:#666; font-size:14px;">
            还没有账号？<a href="javascript:void(0);" @click="showRegister = true" style="color:#409EFF; text-decoration:none;">去注册</a>
          </div>
        </el-tab-pane>
      </el-tabs>
      </div>
      <div v-else>
        <el-form :model="registerForm" label-width="80px" status-icon class="register-form">
            <el-form-item label="昵称" prop="nickname">
              <el-input v-model="registerForm.nickname" placeholder="请输入用户昵称" clearable />
            </el-form-item>
            <el-form-item label="密码" prop="password">
              <el-input v-model="registerForm.password" type="password" show-password placeholder="请设置密码，至少6位" clearable />
            </el-form-item>
            <el-form-item label="确认密码" prop="confirmPassword">
              <el-input v-model="registerForm.confirmPassword" type="password" show-password placeholder="请确认密码" clearable />
            </el-form-item>
            <el-form-item label="手机号" prop="phone">
              <el-input v-model="registerForm.phone" placeholder="请输入手机号" clearable />
            </el-form-item>
            <el-form-item label="验证码" prop="code">
              <el-row gutter="10">
                <el-col :span="16">
                  <el-input v-model="registerForm.code" placeholder="请输入验证码" clearable />
                </el-col>
                <el-col :span="8">
                  <el-button type="primary" :disabled="!canSendCode || loading" @click="handleSendCode" style="width:100%">
                    {{ countdown > 0 ? `${countdown}s后重试` : '获取验证码' }}
                  </el-button>
                </el-col>
              </el-row>
            </el-form-item>
            <el-form-item style="display: flex; justify-content: center; margin-top: 24px;">
              <el-button type="primary" :loading="loading" :disabled="!canRegister" style="width:200px; height: 42px; font-size: 16px; border-radius: 21px;" @click="handleRegister">注册</el-button>
            </el-form-item>
            <el-form-item v-if="error">
              <el-alert :title="error" type="error" show-icon :closable="false" />
            </el-form-item>
          </el-form>
          <div style="text-align:center; margin-top:20px; color:#666; font-size:14px;">
            已有账号？<a href="javascript:void(0);" @click="showRegister = false" style="color:#409EFF; text-decoration:none;">去登录</a>
          </div>
        </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../stores/auth.js'
import { useRouter } from 'vue-router'

const router = useRouter()
const activeTab = ref('phoneLogin')
const error = ref(null)
const loading = ref(false)
const countdown = ref(0)
const showRegister = ref(false)
let countdownInterval = null

const phoneLoginForm = ref({
  phone: '',
  code: '',
  rememberMe: false
})
const passwordLoginForm = ref({
  nickname: '',
  password: '',
  rememberMe: false
})
const registerForm = ref({
  nickname: '',
  password: '',
  phone: '',
  code: '',
  agreeTerms: false
})

const authStore = useAuthStore()
const { sendCode, register, loginWithCode, loginWithPassword, login, logout } = authStore

const switchTab = (tab) => {
  activeTab.value = tab
  error.value = null
  loading.value = false
  countdown.value = 0
  clearInterval(countdownInterval)
}

const handleSendCode = async () => {
  const phone = showRegister.value ? registerForm.value.phone : (activeTab.value === 'phoneLogin' ? phoneLoginForm.value.phone : null)
  if (!phone) {
    error.value = '请输入手机号'
    return
  }
  if (!/^1[3-9]\d{9}$/.test(phone)) {
    error.value = '请输入正确的手机号'
    return
  }
  const type = showRegister.value ? 'register' : 'login'
  loading.value = true
  const result = await sendCode({ phone_number: phone, type })
  loading.value = false
  if (result.success) {
    startCountdown()
    error.value = null
    ElMessage.success('验证码已发送')
  } else {
    error.value = result.message || '验证码发送失败'
  }
}

const startCountdown = () => {
  countdown.value = 60
  countdownInterval = setInterval(() => {
    countdown.value--
    if (countdown.value <= 0) {
      clearInterval(countdownInterval)
      countdownInterval = null
    }
  }, 1000)
}

const handlePhoneLogin = async () => {
  if (!phoneLoginForm.value.phone || !phoneLoginForm.value.code) {
    error.value = '请填写手机号和验证码'
    return
  }
  loading.value = true
  const result = await loginWithCode(phoneLoginForm.value.phone, phoneLoginForm.value.code)
  loading.value = false
  if (result.success) {
    error.value = null
    ElMessage.success('登录成功')
    window.dispatchEvent(new CustomEvent('auth-state-changed'))
    setTimeout(() => {
      router.push('/chat')
    }, 500)
  } else {
    error.value = result.message || '登录失败'
  }
}

const handlePasswordLogin = async () => {
  if (!passwordLoginForm.value.nickname || !passwordLoginForm.value.password) {
    error.value = '请填写帐号和密码'
    return
  }
  loading.value = true
  // 使用用户名+密码登录
  const result = await loginWithPassword(passwordLoginForm.value.nickname, passwordLoginForm.value.password)
  console.log('登录结果:', result)
  loading.value = false
  if (result.success) {
    error.value = null
    ElMessage.success('登录成功')
    window.dispatchEvent(new CustomEvent('auth-state-changed'))
    setTimeout(() => {
      router.push('/chat')
    }, 500)
  } else {
    error.value = result.message || '登录失败'
  }
}

const handleRegister = async () => {
  if (!registerForm.value.nickname || !registerForm.value.phone || !registerForm.value.code || !registerForm.value.password) {
    error.value = '请填写完整信息'
    return
  }
  if (registerForm.value.password.length < 6) {
    error.value = '密码长度至少6位'
    return
  }
  loading.value = true
  const result = await register({ nickname: registerForm.value.nickname, phone_number: registerForm.value.phone, code: registerForm.value.code, password: registerForm.value.password })
  loading.value = false
  if (result.success) {
    error.value = null
    ElMessage.success('注册成功')
    window.dispatchEvent(new CustomEvent('auth-state-changed'))
    setTimeout(() => {
      router.push('/chat')
    }, 500)
  } else {
    error.value = result.message || '注册失败'
  }
}

const canSendCode = computed(() => {
  const phone = showRegister.value ? registerForm.value.phone : (activeTab.value === 'phoneLogin' ? phoneLoginForm.value.phone : null)
  return phone && /^1[3-9]\d{9}$/.test(phone) && countdown.value === 0
})
const canPhoneLogin = computed(() => {
  return phoneLoginForm.value.phone && phoneLoginForm.value.code && !loading.value
})
const canPasswordLogin = computed(() => {
  return passwordLoginForm.value.nickname && passwordLoginForm.value.password && !loading.value
})
const canRegister = computed(() => {
  return registerForm.value.nickname && registerForm.value.phone && registerForm.value.code && registerForm.value.password && !loading.value
})

onUnmounted(() => {
  if (countdownInterval) {
    clearInterval(countdownInterval)
    countdownInterval = null
  }
})
</script>

<style scoped>
.box-card {
  box-shadow: 0 8px 32px 0 rgba(31, 38, 135, 0.37);
  backdrop-filter: blur(8px);
  border-radius: 20px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: rgba(255, 255, 255, 0.95);
}

.custom-tabs :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

.custom-tabs :deep(.el-tabs__item) {
  font-size: 16px;
  font-weight: 500;
  color: #666;
}

.custom-tabs :deep(.el-tabs__item.is-active) {
  color: #409EFF;
  font-weight: 600;
}

.custom-tabs :deep(.el-tabs__active-bar) {
  height: 3px;
  border-radius: 1.5px;
}

.login-form :deep(.el-form-item__label),
.register-form :deep(.el-form-item__label) {
  font-weight: 500;
  color: #2c3e50;
}

.login-form :deep(.el-input__wrapper),
.register-form :deep(.el-input__wrapper) {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.login-form :deep(.el-input__wrapper:hover),
.register-form :deep(.el-input__wrapper:hover) {
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
}
</style>
