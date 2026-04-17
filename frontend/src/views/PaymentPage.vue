<template>
  <div class="min-h-[60vh] flex items-center justify-center">
    <div class="max-w-md w-full mx-4">
      <div class="rose-shell p-8 text-center">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <!-- Processing with QR code -->
          <div v-if="status === 'processing'" class="space-y-4">
            <!-- QR Code area -->
            <div v-if="qrCode" class="space-y-3">
              <h2 class="font-display font-bold text-xl">{{ t('payment.scanToPay') || '扫码支付' }}</h2>
              <div class="flex justify-center">
                <div class="p-3 bg-white rounded-xl shadow-sm inline-block">
                  <qrcode-vue :value="qrCode" :size="220" level="M" />
                </div>
              </div>
              <p class="text-sm text-muted-foreground">{{ t('payment.scanQrTip') || '请使用支付宝/微信扫描二维码完成支付' }}</p>
              <div class="flex items-center justify-center gap-2 text-xs text-muted-foreground">
                <svg class="w-4 h-4 animate-spin text-primary" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
                {{ t('payment.waitingForPayment') || '等待支付结果...' }}
              </div>
            </div>
            <!-- No QR, just spinner -->
            <div v-else class="space-y-4">
              <div class="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mx-auto animate-pulse">
                <svg class="w-8 h-8 text-primary animate-spin" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
              </div>
              <h2 class="font-display font-bold text-xl">{{ t('payment.processing') }}</h2>
              <p class="text-sm text-muted-foreground">{{ t('payment.waitingForPayment') }}</p>
            </div>
          </div>

          <!-- Success -->
          <div v-else-if="status === 'success'" class="space-y-4">
            <div class="w-16 h-16 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center mx-auto">
              <svg class="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" /></svg>
            </div>
            <h2 class="font-display font-bold text-xl">{{ t('payment.paymentSuccess') }}</h2>
            <p class="text-sm text-muted-foreground">{{ t('payment.paymentSuccessDesc') }}</p>
            <router-link to="/dashboard" class="inline-block px-6 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose mt-2">
              {{ t('layout.sidebar.dashboard') }}
            </router-link>
          </div>

          <!-- Failed -->
          <div v-else class="space-y-4">
            <div class="w-16 h-16 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center mx-auto">
              <svg class="w-8 h-8 text-red-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
            </div>
            <h2 class="font-display font-bold text-xl">{{ t('payment.paymentFailed') }}</h2>
            <p class="text-sm text-muted-foreground">{{ t('payment.paymentFailedDesc') }}</p>
            <button @click="retry" class="inline-block px-6 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose mt-2">
              {{ t('payment.retry') }}
            </button>
          </div>

          <!-- Order info -->
          <div class="mt-6 p-4 rounded-xl bg-primary/5 dark:bg-white/5 text-left text-sm">
            <div class="flex justify-between mb-1">
              <span class="text-muted-foreground">{{ t('order.orderNumber') }}</span>
              <span class="font-mono text-xs">{{ orderId }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { orderAPI } from '@/api'
import QrcodeVue from 'qrcode.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const status = ref('processing')
const orderId = computed(() => route.query.order || 'N/A')
const qrCode = ref('')
let pollTimer = null

const retry = () => {
  router.go(-1)
}

const checkOrderStatus = async () => {
  if (orderId.value === 'N/A') return
  try {
    const res = await orderAPI.getDetail(orderId.value)
    const order = res.data || res
    if (order) {
      if (order.status === 'paid' || order.status === 'completed') {
        status.value = 'success'
        clearInterval(pollTimer)
      } else if (order.status === 'cancelled' || order.status === 'failed') {
        status.value = 'failed'
        clearInterval(pollTimer)
      }
    }
  } catch (e) { /* empty */ }
}

onMounted(async () => {
  // Check if already paid (balance payment)
  if (route.query.status === 'paid') {
    status.value = 'success'
    return
  }

  // Check for QR code URL from query
  const qrUrl = route.query.qr_code || ''
  if (qrUrl) {
    qrCode.value = qrUrl
  }

  // Poll order status every 3 seconds
  checkOrderStatus()
  pollTimer = setInterval(checkOrderStatus, 3000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>
