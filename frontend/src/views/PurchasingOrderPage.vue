<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('order.confirmOrder') }}</h1>

    <div class="max-w-2xl mx-auto">
      <div class="rose-shell p-6">
        <div class="rose-grid"></div>
        <div class="relative z-10 space-y-5">
          <!-- Order summary -->
          <div class="p-4 rounded-xl bg-primary/5 dark:bg-white/5">
            <div class="flex items-center justify-between mb-2">
              <span class="font-semibold">{{ planName }}</span>
              <span class="text-xs text-muted-foreground">#{{ orderNo }}</span>
            </div>
            <div class="text-sm text-muted-foreground">{{ duration }} {{ t('main.Month') }}</div>
          </div>

          <!-- Payment method -->
          <div>
            <h3 class="font-semibold mb-3">{{ t('payment.paymentMethod') }}</h3>
            <div class="grid grid-cols-2 gap-3">
              <button v-for="m in methods" :key="m.id" @click="payMethod = m.id" :class="['p-4 rounded-xl border text-center transition-all', payMethod === m.id ? 'border-primary bg-primary/10' : 'border-primary/10 dark:border-white/8 hover:bg-primary/5']">
                <div class="text-2xl mb-1">{{ m.icon }}</div>
                <div class="text-sm font-medium">{{ m.name }}</div>
              </button>
            </div>
          </div>

          <!-- Total -->
          <div class="flex items-center justify-between p-4 rounded-xl bg-primary/5 dark:bg-white/5">
            <span class="font-semibold">{{ t('subscribe.billing.total') }}</span>
            <span class="text-2xl font-display font-bold rose-section-title">¥{{ totalPrice }}</span>
          </div>

          <!-- Pay button -->
          <button @click="handlePay" :disabled="paying" class="w-full py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300 disabled:opacity-50">
            {{ paying ? t('payment.processing') : t('payment.payNow') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { commonAPI, orderAPI } from '@/api'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const payMethod = ref('')
const paying = ref(false)
const plan = ref(null)
const orderNo = ref('')
const methods = ref([])

const planId = computed(() => parseInt(route.query.plan) || 1)
const duration = computed(() => parseInt(route.query.duration) || 1)
const planName = computed(() => plan.value?.name || 'Plan')

const totalPrice = computed(() => {
  const base = plan.value?.price || 35
  let discount = 1
  if (duration.value === 3) discount = 0.95
  if (duration.value === 6) discount = 0.9
  if (duration.value === 12) discount = 0.8
  return (base * duration.value * discount).toFixed(0)
})

const iconMap = {
  alipay: '💳',
  wechat: '💬',
  stripe: '💳',
  usdt: '₿',
  codepay: '💰',
  yipay: '💰',
}

onMounted(async () => {
  try {
    const [planRes, payRes] = await Promise.all([
      commonAPI.getPlans(),
      commonAPI.getPaymentMethods(),
    ])
    const plans = planRes.data || planRes || []
    plan.value = plans.find(p => p.id === planId.value) || plans[0] || null

    const paymentList = payRes.data || payRes || []
    methods.value = paymentList.map(m => ({
      id: m.type,
      name: m.name,
      icon: m.icon || iconMap[m.type] || '💳',
    }))
    // 余额支付始终可用
    methods.value.push({ id: 'balance', name: t('wallet.balance'), icon: '👛' })
    if (methods.value.length > 0) {
      payMethod.value = methods.value[0].id
    }
  } catch (e) { /* empty */ }
})

const handlePay = async () => {
  paying.value = true
  try {
    const res = await orderAPI.buy({ plan_id: planId.value, duration: duration.value, payment_method: payMethod.value })
    const data = res.data || res
    orderNo.value = data.order_no || ''
    const status = data.status || 'pending'
    const payUrl = data.pay_url || ''
    const qrCode = data.qr_code || ''
    const payType = data.pay_type || ''
    const message = data.message || ''

    if (status === 'paid') {
      // 余额支付成功，直接跳转成功页
      router.push('/payment?order=' + orderNo.value + '&status=paid')
    } else if (qrCode) {
      // 第三方支付：跳到支付页显示二维码
      router.push('/payment?order=' + orderNo.value + '&qr_code=' + encodeURIComponent(qrCode))
    } else if (message) {
      // 余额不足等提示
      alert(message)
      paying.value = false
    } else {
      router.push('/payment?order=' + orderNo.value)
    }
  } catch (e) {
    paying.value = false
    alert(e.response?.data?.message || '下单失败')
  }
}
</script>
