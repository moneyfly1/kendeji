<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('components.menu.profile') }}</h1>

    <!-- User Info Card -->
    <div class="rose-shell p-5">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <div class="flex items-center gap-4 mb-5">
          <div class="w-16 h-16 rounded-2xl bg-gradient-to-br from-primary to-rose-500 flex items-center justify-center text-white text-2xl font-bold shadow-rose-light">
            {{ (authStore.user?.name || authStore.user?.email || '?')[0].toUpperCase() }}
          </div>
          <div>
            <h2 class="text-lg font-semibold">{{ authStore.user?.name || authStore.user?.email }}</h2>
            <p class="text-sm text-muted-foreground">{{ authStore.user?.email }}</p>
            <div class="flex items-center gap-2 mt-1">
              <span :class="['px-2 py-0.5 rounded-full text-xs font-medium', authStore.user?.status === 'active' ? 'bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-400' : 'bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-400']">
                {{ authStore.user?.status === 'active' ? '正常' : '已禁用' }}
              </span>
              <span v-if="authStore.user?.is_admin" class="px-2 py-0.5 rounded-full text-xs font-medium bg-purple-100 dark:bg-purple-900/30 text-purple-700 dark:text-purple-400">管理员</span>
            </div>
          </div>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
          <div class="p-3 rounded-xl bg-primary/5 dark:bg-white/5 text-center">
            <div class="text-xs text-muted-foreground mb-1">余额</div>
            <div class="text-sm font-semibold">¥{{ Number(authStore.user?.balance || 0).toFixed(2) }}</div>
          </div>
          <div class="p-3 rounded-xl bg-primary/5 dark:bg-white/5 text-center">
            <div class="text-xs text-muted-foreground mb-1">佣金</div>
            <div class="text-sm font-semibold">¥{{ Number(authStore.user?.commission_balance || 0).toFixed(2) }}</div>
          </div>
          <div class="p-3 rounded-xl bg-primary/5 dark:bg-white/5 text-center">
            <div class="text-xs text-muted-foreground mb-1">佣金比例</div>
            <div class="text-sm font-semibold">{{ ((authStore.user?.commission_rate || 0) * 100).toFixed(0) }}%</div>
          </div>
          <div class="p-3 rounded-xl bg-primary/5 dark:bg-white/5 text-center">
            <div class="text-xs text-muted-foreground mb-1">注册时间</div>
            <div class="text-sm font-semibold">{{ (authStore.user?.created_at || '').slice(0, 10) }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Third-party Accounts -->
    <div class="rose-shell p-5">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <h3 class="font-semibold mb-4 flex items-center gap-2">
          <svg class="w-4 h-4 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" /></svg>
          {{ t('profile.accountSettings.thirdPartyAccounts') }}
        </h3>
        <div class="space-y-3">
          <div class="flex items-center justify-between p-3 rounded-xl bg-primary/5 dark:bg-white/5">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-lg bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center">
                <svg class="w-4 h-4 text-blue-600 dark:text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" /></svg>
              </div>
              <div>
                <div class="text-sm font-medium">Email</div>
                <div class="text-xs text-muted-foreground">{{ authStore.user?.email || '-' }}</div>
              </div>
            </div>
            <span class="px-3 py-1 rounded-full bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-400 text-xs font-medium">{{ t('profile.accountSettings.bound') }}</span>
          </div>
          <div class="flex items-center justify-between p-3 rounded-xl bg-primary/5 dark:bg-white/5">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-lg bg-sky-100 dark:bg-sky-900/30 flex items-center justify-center">
                <svg class="w-4 h-4 text-sky-600 dark:text-sky-400" viewBox="0 0 24 24" fill="currentColor"><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm4.64 6.8c-.15 1.58-.8 5.42-1.13 7.19-.14.75-.42 1-.68 1.03-.58.05-1.02-.38-1.58-.75-.88-.58-1.38-.94-2.23-1.5-.99-.65-.35-1.01.22-1.59.15-.15 2.71-2.48 2.76-2.69a.2.2 0 00-.05-.18c-.06-.05-.14-.03-.21-.02-.09.02-1.49.95-4.22 2.79-.4.27-.76.41-1.08.4-.36-.01-1.04-.2-1.55-.37-.63-.2-1.12-.31-1.08-.66.02-.18.27-.36.74-.55 2.92-1.27 4.86-2.11 5.83-2.51 2.78-1.16 3.35-1.36 3.73-1.36.08 0 .27.02.39.12.1.08.13.19.14.27-.01.06.01.24 0 .38z"/></svg>
              </div>
              <div>
                <div class="text-sm font-medium">Telegram</div>
                <div class="text-xs text-muted-foreground">{{ authStore.user?.telegram_id || '未绑定' }}</div>
              </div>
            </div>
            <button @click="showTelegram = true" class="px-3 py-1 rounded-full border border-primary/20 text-xs font-medium text-primary hover:bg-primary/5 transition-colors">
              {{ authStore.user?.telegram_id ? t('profile.accountSettings.unbind') : t('profile.accountSettings.bind') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Notification Settings -->
    <div class="rose-shell p-5">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <h3 class="font-semibold mb-4 flex items-center gap-2">
          <svg class="w-4 h-4 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" /></svg>
          {{ t('profile.notificationSettings.title') }}
        </h3>
        <div class="space-y-3">
          <div v-for="item in notifyItems" :key="item.key" class="flex items-center justify-between p-3 rounded-xl bg-primary/5 dark:bg-white/5">
            <span class="text-sm">{{ item.label }}</span>
            <button @click="item.enabled = !item.enabled" :class="['relative w-11 h-6 rounded-full transition-colors duration-200', item.enabled ? 'bg-primary' : 'bg-gray-300 dark:bg-gray-600']">
              <span :class="['absolute top-0.5 left-0.5 w-5 h-5 rounded-full bg-white shadow transition-transform duration-200', item.enabled ? 'translate-x-5' : '']"></span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Change Password -->
    <div class="rose-shell p-5">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <h3 class="font-semibold mb-4 flex items-center gap-2">
          <svg class="w-4 h-4 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" /></svg>
          {{ t('profile.accountSettings.changePassword') }}
        </h3>
        <form @submit.prevent="changePassword" class="space-y-4 max-w-md">
          <div>
            <label class="block text-sm font-medium mb-1.5">{{ t('profile.accountSettings.oldPassword') }}</label>
            <input v-model="pwForm.old_password" type="password" class="form-input" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1.5">{{ t('profile.accountSettings.newPassword') }}</label>
            <input v-model="pwForm.new_password" type="password" class="form-input" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1.5">{{ t('profile.accountSettings.confirmPassword') }}</label>
            <input v-model="pwForm.confirm_password" type="password" class="form-input" />
          </div>
          <button type="submit" class="px-6 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light hover:shadow-rose transition-all duration-300">
            {{ t('profile.accountSettings.save') }}
          </button>
        </form>
      </div>
    </div>

    <!-- Telegram Bind Modal -->
    <div v-if="showTelegram" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4" @click.self="showTelegram = false">
      <div class="rose-shell p-6 w-full max-w-sm">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="flex items-start justify-between mb-4">
            <h2 class="font-display font-bold text-lg">绑定 Telegram</h2>
            <button @click="showTelegram = false" class="p-1 rounded-lg hover:bg-primary/5 transition-colors">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
          </div>
          <form @submit.prevent="bindTelegram" class="space-y-4">
            <div>
              <label class="block text-sm font-medium mb-1.5">Telegram ID</label>
              <input v-model="telegramId" type="text" placeholder="输入你的 Telegram 数字 ID" class="form-input" />
            </div>
            <div class="flex gap-3">
              <button type="button" @click="showTelegram = false" class="flex-1 py-2.5 rounded-xl border border-primary/20 text-sm font-medium hover:bg-primary/5 transition-colors">取消</button>
              <button type="submit" class="flex-1 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light">确认</button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores'
import { userAPI } from '@/api'

const { t } = useI18n()
const authStore = useAuthStore()

const showTelegram = ref(false)
const telegramId = ref(authStore.user?.telegram_id || '')

const notifyItems = reactive([
  { key: 'balance', label: t('profile.notificationSettings.balanceChange'), enabled: true },
  { key: 'login', label: t('profile.notificationSettings.loginNotification'), enabled: false },
  { key: 'subscribe', label: t('profile.notificationSettings.subscribeNotification'), enabled: true },
  { key: 'finance', label: t('profile.notificationSettings.financeNotification'), enabled: true },
])

const pwForm = ref({ old_password: '', new_password: '', confirm_password: '' })

const changePassword = async () => {
  if (pwForm.value.new_password !== pwForm.value.confirm_password) {
    alert(t('auth.register.passwordMismatch'))
    return
  }
  try {
    await userAPI.changePassword(pwForm.value)
    alert(t('profile.accountSettings.passwordChanged'))
    pwForm.value = { old_password: '', new_password: '', confirm_password: '' }
  } catch (e) {
    alert(e.response?.data?.message || t('components.error.unknown'))
  }
}

const bindTelegram = async () => {
  try {
    await userAPI.bindTelegram({ telegram_id: telegramId.value })
    authStore.user.telegram_id = telegramId.value
    showTelegram.value = false
  } catch (e) {
    alert(e.response?.data?.message || '绑定失败')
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
:is(.dark) .form-input {
  border-color: rgb(255 255 255 / 0.08);
  background: rgb(255 255 255 / 0.05);
}
</style>
