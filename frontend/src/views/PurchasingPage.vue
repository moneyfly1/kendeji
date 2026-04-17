<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('subscribe.buySubscription') }}</h1>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Left: Plan detail -->
      <div class="lg:col-span-2 space-y-5">
        <div class="rose-shell p-6">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <h3 class="font-display font-bold text-lg mb-2">{{ t('subscribe.detail.productDetail') }}</h3>
            <div v-if="selectedPlan" class="space-y-4">
              <div class="flex items-center justify-between">
                <span class="text-lg font-semibold">{{ selectedPlan.name }}</span>
                <span class="text-2xl font-display font-bold rose-section-title">¥{{ selectedPlan.price }}</span>
              </div>
              <p class="text-sm text-muted-foreground">{{ selectedPlan.desc }}</p>
              <div class="grid grid-cols-2 gap-3">
                <div class="p-3 rounded-xl bg-primary/5 dark:bg-white/5 text-center">
                  <div class="text-xs text-muted-foreground">{{ t('subscribe.detail.connectedDevices') }}</div>
                  <div class="font-semibold">{{ selectedPlan.devices }}</div>
                </div>
                <div class="p-3 rounded-xl bg-primary/5 dark:bg-white/5 text-center">
                  <div class="text-xs text-muted-foreground">{{ t('subscribe.detail.cycle') || '周期' }}</div>
                  <div class="font-semibold">{{ selectedPlan.cycle === 'monthly' ? '月付' : selectedPlan.cycle === 'quarterly' ? '季付' : '年付' }}</div>
                </div>
              </div>
            </div>
            <div v-else class="text-center py-8 text-muted-foreground">Select a plan</div>
          </div>
        </div>

        <!-- Duration -->
        <div class="rose-shell p-6">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <h3 class="font-semibold mb-3">{{ t('subscribe.purchaseDuration') }}</h3>
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
              <button v-for="d in durations" :key="d.value" @click="duration = d.value" :class="['p-3 rounded-xl text-sm font-medium text-center transition-all border', duration === d.value ? 'border-primary bg-primary/10 text-primary' : 'border-primary/10 dark:border-white/8 hover:bg-primary/5']">
                {{ d.label }}
                <div v-if="d.discount" class="text-xs text-primary mt-0.5">{{ d.discount }}</div>
              </button>
            </div>
          </div>
        </div>

        <!-- Coupon -->
        <div class="rose-shell p-6">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <h3 class="font-semibold mb-3">{{ t('subscribe.coupon') }}</h3>
            <div class="flex gap-3">
              <input v-model="coupon" type="text" class="flex-1 px-4 py-2.5 rounded-xl border border-primary/12 dark:border-white/8 bg-white/80 dark:bg-white/5 text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 transition-all" :placeholder="t('subscribe.enterCoupon')" />
              <button class="px-5 py-2.5 rounded-xl border border-primary/20 text-sm font-medium text-primary hover:bg-primary/5 transition-colors">Apply</button>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: Billing -->
      <div>
        <div class="rose-shell p-6 sticky top-20">
          <div class="rose-grid"></div>
          <div class="relative z-10">
            <h3 class="font-display font-bold text-lg mb-4">{{ t('subscribe.billing.billingTitle') }}</h3>
            <div class="space-y-3 text-sm">
              <div class="flex justify-between">
                <span class="text-muted-foreground">{{ t('subscribe.billing.originalPrice') }}</span>
                <span>¥{{ selectedPlan?.price || 0 }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-muted-foreground">{{ t('subscribe.billing.duration') }}</span>
                <span>{{ duration }} {{ t('main.Month') }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-muted-foreground">{{ t('subscribe.billing.fee') }}</span>
                <span>¥{{ totalPrice }}</span>
              </div>
              <hr class="border-primary/10 dark:border-white/5" />
              <div class="flex justify-between font-bold text-lg">
                <span>{{ t('subscribe.billing.total') }}</span>
                <span class="rose-section-title">¥{{ totalPrice }}</span>
              </div>
            </div>
            <button @click="handleBuy" class="w-full mt-5 py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300">
              {{ t('subscribe.buyNow') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { commonAPI } from '@/api'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const duration = ref(1)
const coupon = ref('')
const plans = ref([])

const durations = [
  { value: 1, label: '1 Month' },
  { value: 3, label: '3 Months', discount: '-5%' },
  { value: 6, label: '6 Months', discount: '-10%' },
  { value: 12, label: '12 Months', discount: '-20%' },
]

const selectedPlan = computed(() => {
  const planId = parseInt(route.query.plan) || 1
  return plans.value.find(p => p.id === planId) || plans.value[0]
})

const totalPrice = computed(() => {
  const base = selectedPlan.value?.price || 0
  let discount = 1
  if (duration.value === 3) discount = 0.95
  if (duration.value === 6) discount = 0.9
  if (duration.value === 12) discount = 0.8
  return (base * duration.value * discount).toFixed(0)
})

const handleBuy = () => {
  router.push(`/purchasing/order/?plan=${selectedPlan.value.id}&duration=${duration.value}`)
}

onMounted(async () => {
  try {
    const res = await commonAPI.getPlans()
    const raw = res.data || res || []
    plans.value = raw.map(p => ({
      ...p,
      devices: p.device_limit === -1 ? 'No Limit' : String(p.device_limit || 'No Limit'),
      desc: p.description || ''
    }))
  } catch (e) { console.error(e) }
})
</script>
