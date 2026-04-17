<template>
  <div class="min-h-screen flex">
    <!-- Left: Lottie animation (hidden on mobile) -->
    <div class="hidden lg:flex lg:w-1/2 items-center justify-center bg-gradient-to-br from-primary/5 to-rose-100/50 dark:from-primary/10 dark:to-gray-900 p-12">
      <div class="max-w-md">
        <div class="w-full aspect-square rounded-3xl overflow-hidden bg-white/30 dark:bg-white/5 backdrop-blur-sm border border-primary/10 dark:border-white/5 p-8 flex items-center justify-center">
          <!-- lottie animation placeholder -->
          <div class="text-center">
            <div class="w-20 h-20 rounded-2xl bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold text-3xl shadow-rose mx-auto mb-6">肯</div>
            <h2 class="font-display font-bold text-2xl mb-2">肯の机</h2>
            <p class="text-muted-foreground">不将就</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Right: Auth form -->
    <div class="flex-1 flex items-center justify-center p-6">
      <div class="w-full max-w-md">
        <!-- Logo (mobile) -->
        <div class="lg:hidden flex items-center gap-3 mb-8">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold text-xl shadow-rose">肯</div>
          <span class="font-display font-bold text-xl">肯の机</span>
        </div>

        <div class="rose-shell p-8">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <!-- Tab switcher -->
            <div class="flex gap-1 p-1 rounded-xl bg-primary/5 dark:bg-white/5 mb-6">
              <button @click="mode = 'login'" :class="['flex-1 py-2.5 rounded-lg text-sm font-semibold transition-all', mode === 'login' ? 'bg-white dark:bg-gray-800 shadow-sm text-primary' : 'text-muted-foreground hover:text-foreground']">
                {{ t('auth.login.title') }}
              </button>
              <button @click="mode = 'register'" :class="['flex-1 py-2.5 rounded-lg text-sm font-semibold transition-all', mode === 'register' ? 'bg-white dark:bg-gray-800 shadow-sm text-primary' : 'text-muted-foreground hover:text-foreground']">
                {{ t('auth.register.title') }}
              </button>
            </div>

            <!-- Login Form -->
            <form v-if="mode === 'login'" @submit.prevent="handleLogin" class="space-y-4">
              <div>
                <label class="block text-sm font-medium mb-1.5">Email</label>
                <input v-model="loginForm.email" type="email" required class="form-input" :placeholder="t('auth.login.email')" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1.5">Password</label>
                <input v-model="loginForm.password" type="password" required class="form-input" placeholder="••••••••" />
              </div>
              <div class="text-right">
                <button type="button" @click="mode = 'forgot'" class="text-xs text-primary hover:underline">忘记密码？</button>
              </div>
              <div v-if="error" class="text-sm text-red-500 bg-red-50 dark:bg-red-900/20 rounded-lg p-3">{{ error }}</div>
              <button type="submit" :disabled="loading" class="w-full py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300 disabled:opacity-50">
                {{ loading ? t('auth.authenticating') : t('auth.login.title') }}
              </button>
            </form>

            <!-- Forgot Password Form -->
            <form v-else-if="mode === 'forgot'" @submit.prevent="handleForgotPassword" class="space-y-4">
              <h3 class="text-lg font-semibold text-center mb-2">重置密码</h3>
              <div>
                <label class="block text-sm font-medium mb-1.5">Email</label>
                <input v-model="forgotForm.email" type="email" required class="form-input" placeholder="your@email.com" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1.5">验证码</label>
                <div class="flex gap-2">
                  <input v-model="forgotForm.code" type="text" required class="form-input flex-1" placeholder="000000" />
                  <button type="button" @click="sendResetCode" :disabled="codeCooldown > 0" class="px-4 py-2.5 rounded-xl border border-primary/20 text-sm font-medium text-primary hover:bg-primary/5 transition-colors whitespace-nowrap disabled:opacity-50">
                    {{ codeCooldown > 0 ? `${codeCooldown}s` : '发送验证码' }}
                  </button>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1.5">新密码</label>
                <input v-model="forgotForm.new_password" type="password" required minlength="6" class="form-input" placeholder="至少6位" />
              </div>
              <div v-if="error" class="text-sm text-red-500 bg-red-50 dark:bg-red-900/20 rounded-lg p-3">{{ error }}</div>
              <div v-if="resetSuccess" class="text-sm text-green-600 bg-green-50 dark:bg-green-900/20 rounded-lg p-3">密码重置成功，请登录</div>
              <button type="submit" :disabled="loading" class="w-full py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300 disabled:opacity-50">
                {{ loading ? '重置中...' : '重置密码' }}
              </button>
              <div class="text-center">
                <button type="button" @click="mode = 'login'; error = ''; resetSuccess = false" class="text-sm text-primary hover:underline">返回登录</button>
              </div>
            </form>

            <!-- Register Form -->
            <form v-else @submit.prevent="handleRegister" class="space-y-4">
              <div>
                <label class="block text-sm font-medium mb-1.5">Email</label>
                <input v-model="registerForm.email" type="email" required class="form-input" :placeholder="t('auth.register.email')" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1.5">{{ t('auth.get') }}</label>
                <div class="flex gap-2">
                  <input v-model="registerForm.code" type="text" required class="form-input flex-1" placeholder="000000" />
                  <button type="button" @click="sendCode" :disabled="codeCooldown > 0" class="px-4 py-2.5 rounded-xl border border-primary/20 text-sm font-medium text-primary hover:bg-primary/5 transition-colors whitespace-nowrap disabled:opacity-50">
                    {{ codeCooldown > 0 ? `${codeCooldown}s` : t('auth.get') }}
                  </button>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1.5">Password</label>
                <input v-model="registerForm.password" type="password" required class="form-input" placeholder="••••••••" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1.5">{{ t('auth.register.invite') }}</label>
                <input v-model="registerForm.invite_code" type="text" class="form-input" placeholder="Optional" />
              </div>
              <div v-if="error" class="text-sm text-red-500 bg-red-50 dark:bg-red-900/20 rounded-lg p-3">{{ error }}</div>
              <button type="submit" :disabled="loading" class="w-full py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300 disabled:opacity-50">
                {{ loading ? t('auth.authenticating') : t('auth.register.title') }}
              </button>
            </form>

            <!-- Google OAuth -->
            <div class="mt-4">
              <div class="relative my-4">
                <div class="absolute inset-0 flex items-center"><div class="w-full border-t border-primary/10 dark:border-white/5"></div></div>
                <div class="relative flex justify-center text-xs"><span class="bg-white dark:bg-gray-900 px-3 text-muted-foreground">OR</span></div>
              </div>
              <button class="w-full flex items-center justify-center gap-2 py-2.5 rounded-xl border border-primary/10 dark:border-white/8 hover:bg-primary/5 dark:hover:bg-white/5 transition-colors text-sm font-medium">
                <svg class="w-5 h-5" viewBox="0 0 24 24"><path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z" fill="#4285F4"/><path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/><path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/><path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/></svg>
                Continue with Google
              </button>
            </div>

            <!-- Switch mode link -->
            <div class="mt-4 text-center text-sm text-muted-foreground">
              <template v-if="mode === 'login'">
                {{ t('auth.register.existingAccount') }}
                <button @click="mode = 'register'" class="text-primary font-medium hover:underline">{{ t('auth.login.registerAccount') }}</button>
              </template>
              <template v-else>
                {{ t('auth.register.existingAccount') }}
                <button @click="mode = 'login'" class="text-primary font-medium hover:underline">{{ t('auth.register.switchToLogin') }}</button>
              </template>
            </div>

            <!-- TOS / Privacy -->
            <div class="mt-4 text-center text-xs text-muted-foreground">
              <router-link to="/tos" class="hover:text-primary">{{ t('auth.tos') }}</router-link>
              <span class="mx-1">·</span>
              <router-link to="/privacy-policy" class="hover:text-primary">{{ t('auth.privacyPolicy') }}</router-link>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores'
import { commonAPI, authAPI } from '@/api'

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()

const mode = ref('login')
const loading = ref(false)
const error = ref('')
const codeCooldown = ref(0)
const resetSuccess = ref(false)

const loginForm = ref({ email: '', password: '' })
const registerForm = ref({ email: '', code: '', password: '', invite_code: '' })
const forgotForm = ref({ email: '', code: '', new_password: '' })

const handleLogin = async () => {
  error.value = ''
  loading.value = true
  try {
    await authStore.login(loginForm.value)
    await authStore.fetchUser()
    router.push('/dashboard')
  } catch (e) {
    error.value = e.response?.data?.message || t('components.error.unknown')
  } finally {
    loading.value = false
  }
}

const handleRegister = async () => {
  error.value = ''
  loading.value = true
  try {
    await authStore.register(registerForm.value)
    await authStore.fetchUser()
    router.push('/dashboard')
  } catch (e) {
    error.value = e.response?.data?.message || t('components.error.unknown')
  } finally {
    loading.value = false
  }
}

const sendCode = async () => {
  if (codeCooldown.value > 0) return
  try {
    await commonAPI.sendCode({ email: registerForm.value.email })
    codeCooldown.value = 60
    const timer = setInterval(() => {
      codeCooldown.value--
      if (codeCooldown.value <= 0) clearInterval(timer)
    }, 1000)
  } catch (e) {
    error.value = e.response?.data?.message || 'Failed to send code'
  }
}

const sendResetCode = async () => {
  if (codeCooldown.value > 0) return
  if (!forgotForm.value.email) {
    error.value = '请输入邮箱'
    return
  }
  try {
    await authAPI.forgotPassword({ email: forgotForm.value.email })
    codeCooldown.value = 60
    const timer = setInterval(() => {
      codeCooldown.value--
      if (codeCooldown.value <= 0) clearInterval(timer)
    }, 1000)
    error.value = ''
  } catch (e) {
    error.value = e.response?.data?.message || '发送失败'
  }
}

const handleForgotPassword = async () => {
  error.value = ''
  resetSuccess.value = false
  loading.value = true
  try {
    await authAPI.forgotPassword(forgotForm.value)
    resetSuccess.value = true
    forgotForm.value = { email: forgotForm.value.email, code: '', new_password: '' }
  } catch (e) {
    error.value = e.response?.data?.message || '重置失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.form-input {
  @apply w-full px-4 py-2.5 rounded-xl border text-sm transition-all;
  @apply focus:outline-none;
  border-color: oklch(0.64 0.16 11 / 0.12);
  background: rgb(255 255 255 / 0.8);
  backdrop-filter: blur(12px);
}
.form-input:focus {
  box-shadow: 0 0 0 2px oklch(0.64 0.16 11 / 0.3);
  border-color: oklch(0.64 0.16 11 / 0.3);
}
.form-input::placeholder {
  color: oklch(0.55 0.02 10 / 0.5);
}
:is(.dark) .form-input {
  border-color: rgb(255 255 255 / 0.08);
  background: rgb(255 255 255 / 0.05);
}
</style>
