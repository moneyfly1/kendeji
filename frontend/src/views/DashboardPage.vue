<template>
  <div class="space-y-6">
    <!-- Welcome Banner -->
    <div class="rose-shell p-6 overflow-hidden">
      <div class="rose-grid"></div>
      <div class="relative z-10 flex items-center justify-between">
        <div>
          <h1 class="font-display font-bold text-2xl mb-1">{{ t('dashboard.welcome') }}，{{ userName }} 👋</h1>
          <p class="text-sm text-muted-foreground">{{ t('dashboard.welcomeSubtitle') }}</p>
        </div>
        <div class="text-5xl opacity-20">🚀</div>
      </div>
    </div>

    <!-- Expiry Warning -->
    <div v-if="remainingDays > 0 && remainingDays <= 7" class="flex items-center gap-3 p-4 rounded-xl bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800">
      <span class="text-amber-500 text-xl">⚠️</span>
      <span class="text-sm text-amber-700 dark:text-amber-300 flex-1">{{ t('dashboard.expiryWarning', { days: remainingDays }) }}</span>
      <router-link to="/subscribe" class="px-4 py-1.5 rounded-lg bg-amber-500 text-white text-xs font-semibold hover:bg-amber-600 transition-colors">
        {{ t('dashboard.renewNow') }}
      </router-link>
    </div>

    <!-- Announcement -->
    <div v-if="announcement" class="rose-shell p-5">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <div class="flex items-center gap-2 mb-3">
          <svg class="w-5 h-5 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" /></svg>
          <h3 class="font-semibold">{{ t('dashboard.latestAnnouncement') }}</h3>
        </div>
        <div class="prose prose-sm dark:prose-invert max-w-none text-sm" v-html="renderedAnnouncement"></div>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <!-- Plan Card -->
      <div class="rose-panel p-4">
        <div class="flex items-center gap-3 mb-3">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-violet-500 to-purple-600 flex items-center justify-center text-white text-lg shadow-lg">📦</div>
          <span class="text-xs text-muted-foreground">{{ t('dashboard.planName') }}</span>
        </div>
        <p class="font-display font-bold text-lg truncate">{{ subscription?.plan_name || t('dashboard.noPlan') }}</p>
      </div>
      <!-- Devices Card -->
      <div class="rose-panel p-4">
        <div class="flex items-center gap-3 mb-3">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center text-white text-lg shadow-lg">📱</div>
          <span class="text-xs text-muted-foreground">{{ t('dashboard.connectedDevices') }}</span>
        </div>
        <div class="flex items-baseline gap-1">
          <span class="font-display font-bold text-lg" :class="isDeviceOverlimit ? 'text-red-500' : ''">{{ subscription?.current_devices || 0 }}</span>
          <span class="text-muted-foreground text-sm">/</span>
          <span class="text-sm text-muted-foreground">{{ deviceLimitText }}</span>
        </div>
        <div class="mt-2 w-full h-1.5 rounded-full bg-primary/10 dark:bg-white/10 overflow-hidden">
          <div class="h-full rounded-full transition-all duration-500" :class="isDeviceOverlimit ? 'bg-red-500' : 'bg-gradient-to-r from-blue-500 to-cyan-400'" :style="{ width: devicePercent + '%' }"></div>
        </div>
      </div>
      <!-- Remaining Days Card -->
      <div class="rose-panel p-4">
        <div class="flex items-center gap-3 mb-3">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-amber-500 to-orange-500 flex items-center justify-center text-white text-lg shadow-lg">⏰</div>
          <span class="text-xs text-muted-foreground">{{ t('dashboard.remainingDays') }}</span>
        </div>
        <div class="flex items-baseline gap-1">
          <span class="font-display font-bold text-2xl" :class="remainingDays <= 7 ? 'text-amber-500' : remainingDays <= 0 ? 'text-red-500' : ''">{{ remainingDays >= 0 ? remainingDays : '--' }}</span>
          <span class="text-sm text-muted-foreground">{{ t('dashboard.days') }}</span>
        </div>
        <p class="text-xs text-muted-foreground mt-1 truncate">{{ subscription?.expired_at || t('dashboard.unknown') }}</p>
      </div>
      <!-- Status Card -->
      <div class="rose-panel p-4">
        <div class="flex items-center gap-3 mb-3">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-green-500 flex items-center justify-center text-white text-lg shadow-lg">✅</div>
          <span class="text-xs text-muted-foreground">{{ t('dashboard.subscriptionStatus') }}</span>
        </div>
        <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold" :class="statusClass">
          <span class="w-1.5 h-1.5 rounded-full" :class="statusDotClass"></span>
          {{ statusText }}
        </span>
      </div>
    </div>

    <!-- Subscription Section -->
    <div v-if="subscription" class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Left: Subscription URLs -->
      <div class="lg:col-span-2 space-y-5">
        <!-- Subscription URL Display -->
        <div class="rose-shell p-5">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-4">
              <h3 class="font-display font-bold text-lg">{{ t('dashboard.subscriptionUrl') }}</h3>
              <div class="flex gap-2">
                <button @click="showResetConfirm = true" class="text-xs text-muted-foreground hover:text-red-500 transition-colors">
                  {{ t('dashboard.resetSubscription') }}
                </button>
              </div>
            </div>

            <!-- Clash -->
            <div class="mb-4">
              <div class="flex items-center gap-2 mb-2">
                <span class="text-sm font-semibold">⚡ {{ t('dashboard.clashSubscription') }}</span>
                <span class="text-xs text-muted-foreground">{{ t('dashboard.clashTip') }}</span>
              </div>
              <div class="flex gap-2">
                <div class="flex-1 p-2.5 rounded-lg bg-primary/5 dark:bg-white/5 text-xs font-mono break-all select-all truncate">{{ clashUrl }}</div>
                <button @click="copyToClipboard(clashUrl, 'clash')" class="px-3 py-2 rounded-lg bg-primary text-white text-xs font-medium hover:bg-primary/90 transition-colors whitespace-nowrap">
                  {{ copiedType === 'clash' ? '✓' : t('dashboard.copy') }}
                </button>
              </div>
              <div class="flex gap-2 mt-2">
                <a :href="'clash://install-config?url=' + encodeURIComponent(clashUrl)" class="px-3 py-1.5 rounded-lg bg-blue-500/10 text-blue-600 dark:text-blue-400 text-xs font-medium hover:bg-blue-500/20 transition-colors">
                  {{ t('dashboard.importToClash') }}
                </a>
                <a :href="'stash://install-config?url=' + encodeURIComponent(clashUrl)" class="px-3 py-1.5 rounded-lg bg-purple-500/10 text-purple-600 dark:text-purple-400 text-xs font-medium hover:bg-purple-500/20 transition-colors">
                  {{ t('dashboard.importToStash') }}
                </a>
              </div>
            </div>

            <!-- General (V2ray/Shadowrocket) -->
            <div class="mb-4">
              <div class="flex items-center gap-2 mb-2">
                <span class="text-sm font-semibold">🛡️ {{ t('dashboard.v2raySubscription') }}</span>
                <span class="text-xs text-muted-foreground">{{ t('dashboard.v2rayTip') }}</span>
              </div>
              <div class="flex gap-2">
                <div class="flex-1 p-2.5 rounded-lg bg-primary/5 dark:bg-white/5 text-xs font-mono break-all select-all truncate">{{ subUrl }}</div>
                <button @click="copyToClipboard(subUrl, 'general')" class="px-3 py-2 rounded-lg bg-primary text-white text-xs font-medium hover:bg-primary/90 transition-colors whitespace-nowrap">
                  {{ copiedType === 'general' ? '✓' : t('dashboard.copy') }}
                </button>
              </div>
              <div class="flex gap-2 mt-2">
                <a :href="'sub://add/' + btoa(subUrl)" class="px-3 py-1.5 rounded-lg bg-green-500/10 text-green-600 dark:text-green-400 text-xs font-medium hover:bg-green-500/20 transition-colors">
                  {{ t('dashboard.importToShadowrocket') }}
                </a>
              </div>
            </div>

            <!-- SingBox -->
            <div>
              <div class="flex items-center gap-2 mb-2">
                <span class="text-sm font-semibold">📦 {{ t('dashboard.singboxSubscription') }}</span>
                <span class="text-xs text-muted-foreground">{{ t('dashboard.singboxTip') }}</span>
              </div>
              <div class="flex gap-2">
                <div class="flex-1 p-2.5 rounded-lg bg-primary/5 dark:bg-white/5 text-xs font-mono break-all select-all truncate">{{ singboxUrl }}</div>
                <button @click="copyToClipboard(singboxUrl, 'singbox')" class="px-3 py-2 rounded-lg bg-primary text-white text-xs font-medium hover:bg-primary/90 transition-colors whitespace-nowrap">
                  {{ copiedType === 'singbox' ? '✓' : t('dashboard.copy') }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Client Downloads -->
        <div class="rose-shell p-5">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <h3 class="font-display font-bold text-lg mb-4">{{ t('dashboard.download') }}</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <a v-for="client in clients" :key="client.name" :href="client.url" target="_blank"
                class="rose-panel p-3 flex items-center gap-3 hover:shadow-rose-light transition-all duration-200 cursor-pointer group">
                <div class="w-10 h-10 rounded-xl flex items-center justify-center text-lg" :class="client.bgClass">{{ client.icon }}</div>
                <div class="flex-1 min-w-0">
                  <div class="text-sm font-medium group-hover:text-primary transition-colors">{{ client.name }}</div>
                  <div class="text-xs text-muted-foreground">{{ client.platform }}</div>
                </div>
                <svg class="w-4 h-4 text-muted-foreground opacity-0 group-hover:opacity-100 transition-opacity" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" /></svg>
              </a>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: QR Code -->
      <div class="space-y-5">
        <div class="rose-shell p-5 text-center">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <h3 class="font-display font-bold text-lg mb-4">{{ t('dashboard.qrCode') }}</h3>
            <div class="inline-block p-4 bg-white rounded-2xl shadow-sm">
              <QrcodeVue v-if="subUrl" :value="subUrl" :size="200" level="M" />
            </div>
            <p class="text-xs text-muted-foreground mt-3">{{ t('dashboard.scanToSubscribe') }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- No Subscription -->
    <div v-else class="rose-shell p-10 text-center">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <div class="text-6xl mb-4 opacity-50">📭</div>
        <h3 class="font-display font-bold text-xl mb-2">{{ t('dashboard.noPlan') }}</h3>
        <p class="text-muted-foreground mb-6">{{ t('dashboard.noPlanTip') }}</p>
        <router-link to="/subscribe" class="inline-block px-8 py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose hover:shadow-rose-light transition-all duration-200">
          {{ t('dashboard.purchaseSubscription') }}
        </router-link>
      </div>
    </div>

    <!-- Reset Confirm Dialog -->
    <Teleport to="body">
      <div v-if="showResetConfirm" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showResetConfirm = false">
        <div class="bg-white dark:bg-gray-800 rounded-2xl p-6 max-w-sm mx-4 shadow-2xl">
          <h3 class="font-bold text-lg mb-2">{{ t('dashboard.resetSubscription') }}</h3>
          <p class="text-sm text-muted-foreground mb-5">{{ t('dashboard.confirmResetSubscription') }}</p>
          <div class="flex gap-3 justify-end">
            <button @click="showResetConfirm = false" class="px-4 py-2 rounded-lg text-sm font-medium bg-gray-100 dark:bg-gray-700 hover:bg-gray-200 dark:hover:bg-gray-600 transition-colors">
              {{ t('dashboard.cancel') }}
            </button>
            <button @click="resetToken" class="px-4 py-2 rounded-lg text-sm font-medium bg-red-500 text-white hover:bg-red-600 transition-colors">
              {{ t('dashboard.confirm') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSubscribeStore, useAuthStore } from '@/stores'
import { commonAPI, userAPI } from '@/api'
import { marked } from 'marked'
import QrcodeVue from 'qrcode.vue'

const { t } = useI18n()
const subscribeStore = useSubscribeStore()
const authStore = useAuthStore()

const announcement = ref('')
const subUrl = ref('')
const copiedType = ref('')
const showResetConfirm = ref(false)

const renderedAnnouncement = computed(() => {
  try { return marked(announcement.value || '') } catch { return '' }
})

const userName = computed(() => authStore.user?.username || authStore.user?.email?.split('@')[0] || '')
const subscription = computed(() => subscribeStore.subscription)

// Build different format URLs from base subscription URL
const clashUrl = computed(() => {
  if (!subUrl.value) return ''
  const sep = subUrl.value.includes('?') ? '&' : '?'
  return subUrl.value + sep + 'flag=clash'
})
const singboxUrl = computed(() => {
  if (!subUrl.value) return ''
  const sep = subUrl.value.includes('?') ? '&' : '?'
  return subUrl.value + sep + 'flag=singbox'
})

const deviceLimitText = computed(() => {
  const limit = subscription.value?.device_limit
  if (!limit || limit <= 0) return t('dashboard.noLimit')
  return limit
})

const devicePercent = computed(() => {
  if (!subscription.value) return 0
  const limit = subscription.value.device_limit
  if (!limit || limit <= 0) return 0
  const current = subscription.value.current_devices || 0
  return Math.min(100, (current / limit * 100))
})

const isDeviceOverlimit = computed(() => {
  if (!subscription.value) return false
  const limit = subscription.value.device_limit
  if (!limit || limit <= 0) return false
  return (subscription.value.current_devices || 0) > limit
})

const remainingDays = computed(() => {
  if (!subscription.value?.expired_at) return -1
  const exp = new Date(subscription.value.expired_at)
  const now = new Date()
  const diff = Math.ceil((exp - now) / (1000 * 60 * 60 * 24))
  return diff
})

const statusText = computed(() => {
  if (!subscription.value) return t('dashboard.statusInactive')
  if (remainingDays.value <= 0) return t('dashboard.statusExpired')
  return t('dashboard.statusActive')
})
const statusClass = computed(() => {
  if (!subscription.value || remainingDays.value <= 0) return 'bg-red-100 dark:bg-red-900/30 text-red-600 dark:text-red-400'
  return 'bg-green-100 dark:bg-green-900/30 text-green-600 dark:text-green-400'
})
const statusDotClass = computed(() => {
  if (!subscription.value || remainingDays.value <= 0) return 'bg-red-500'
  return 'bg-green-500 animate-pulse'
})

const clients = [
  { name: 'Clash Verge', platform: 'Windows / macOS / Linux', icon: '⚡', url: 'https://github.com/clash-verge-rev/clash-verge-rev/releases', bgClass: 'bg-blue-500/10' },
  { name: 'Shadowrocket', platform: 'iOS', icon: '🚀', url: 'https://apps.apple.com/app/shadowrocket/id932747118', bgClass: 'bg-green-500/10' },
  { name: 'V2rayN', platform: 'Windows', icon: '🔷', url: 'https://github.com/2dust/v2rayN/releases', bgClass: 'bg-indigo-500/10' },
  { name: 'sing-box', platform: 'Multi-platform', icon: '📦', url: 'https://github.com/SagerNet/sing-box/releases', bgClass: 'bg-orange-500/10' },
  { name: 'Stash', platform: 'iOS / macOS', icon: '🗂️', url: 'https://apps.apple.com/app/stash/id1596063349', bgClass: 'bg-purple-500/10' },
  { name: 'Hiddify', platform: 'Multi-platform', icon: '👁️', url: 'https://github.com/hiddify/hiddify-next/releases', bgClass: 'bg-teal-500/10' },
]

const btoa = (str) => window.btoa(str)

const copyToClipboard = async (text, type) => {
  try {
    await navigator.clipboard.writeText(text)
    copiedType.value = type
    setTimeout(() => { copiedType.value = '' }, 2000)
  } catch {
    // fallback
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
    copiedType.value = type
    setTimeout(() => { copiedType.value = '' }, 2000)
  }
}

const resetToken = async () => {
  try {
    await userAPI.resetSubscribeToken()
    showResetConfirm.value = false
    // Reload subscription URL
    const res = await userAPI.getSubscribeURL()
    const data = res.data || res
    subUrl.value = data.url || ''
  } catch (e) {
    console.error('Reset failed', e)
  }
}

onMounted(async () => {
  subscribeStore.loadSubscription()
  authStore.fetchUser()
  try {
    const res = await commonAPI.getAnnouncements()
    const list = res.data || res || []
    if (list.length > 0) {
      announcement.value = list[0].content || ''
    }
  } catch (e) { /* empty */ }
  try {
    const res = await userAPI.getSubscribeURL()
    const data = res.data || res
    subUrl.value = data.url || ''
  } catch (e) { /* empty */ }
})
</script>
