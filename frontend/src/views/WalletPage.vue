<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('components.menu.wallet') }}</h1>

    <!-- Asset Overview -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="rose-shell p-5">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="text-xs text-muted-foreground mb-1">{{ t('wallet.totalAssets') }}</div>
          <div class="text-2xl font-display font-bold rose-section-title">¥{{ totalAssets }}</div>
        </div>
      </div>
      <div class="rose-panel p-5">
        <div class="text-xs text-muted-foreground mb-1">{{ t('wallet.balance') }}</div>
        <div class="text-2xl font-display font-bold">¥{{ balance }}</div>
      </div>
      <div class="rose-panel p-5">
        <div class="text-xs text-muted-foreground mb-1">{{ t('wallet.giftAmount') }}</div>
        <div class="text-2xl font-display font-bold">¥{{ giftAmount }}</div>
      </div>
      <div class="rose-panel p-5">
        <div class="text-xs text-muted-foreground mb-1">{{ t('wallet.commission') }}</div>
        <div class="text-2xl font-display font-bold">¥{{ commission }}</div>
      </div>
    </div>

    <!-- Recharge -->
    <div class="flex justify-end">
      <button @click="showRecharge = true" class="px-5 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light hover:shadow-rose transition-all duration-300">
        {{ t('subscribe.recharge') }}
      </button>
    </div>

    <!-- Recharge Modal -->
    <div v-if="showRecharge" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm" @click.self="showRecharge = false">
      <div class="rose-shell p-6 w-full max-w-md mx-4">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <h3 class="font-display font-bold text-lg mb-4">{{ t('subscribe.recharge') }}</h3>
          <input v-model="rechargeAmount" type="number" min="1" class="w-full px-4 py-2.5 rounded-xl border border-primary/12 dark:border-white/8 bg-white/80 dark:bg-white/5 text-sm mb-4 focus:outline-none focus:ring-2 focus:ring-primary/30" :placeholder="t('subscribe.enterAmount')" />
          <div class="flex gap-3">
            <button @click="showRecharge = false" class="flex-1 py-2.5 rounded-xl border border-primary/20 text-sm font-medium hover:bg-primary/5 transition-colors">Cancel</button>
            <button @click="handleRecharge" :disabled="recharging" class="flex-1 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light disabled:opacity-50">{{ recharging ? t('payment.processing') : t('subscribe.rechargeNow') }}</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Balance Log -->
    <div class="rose-shell overflow-hidden">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <div class="px-5 py-3 border-b border-primary/10 dark:border-white/5">
          <h3 class="font-semibold">{{ t('wallet.balanceLog') }}</h3>
        </div>
        <div v-if="logs.length" class="divide-y divide-primary/5 dark:divide-white/3">
          <div v-for="log in logs" :key="log.id" class="flex items-center justify-between px-5 py-3 hover:bg-primary/3 dark:hover:bg-white/3 transition-colors">
            <div>
              <div class="text-sm font-medium">{{ log.title }}</div>
              <div class="text-xs text-muted-foreground">{{ log.created_at }}</div>
            </div>
            <div :class="['font-semibold text-sm', log.amount > 0 ? 'text-green-600' : 'text-red-500']">
              {{ log.amount > 0 ? '+' : '' }}¥{{ (log.amount / 100).toFixed(2) }}
            </div>
          </div>
        </div>
        <EmptyState v-else />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores'
import { userAPI } from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()

const showRecharge = ref(false)
const rechargeAmount = ref('')
const recharging = ref(false)
const logs = ref([])

const balance = computed(() => ((authStore.user?.balance || 0) / 100).toFixed(2))
const giftAmount = computed(() => ((authStore.user?.gift_amount || 0) / 100).toFixed(2))
const commission = computed(() => ((authStore.user?.commission_balance || 0) / 100).toFixed(2))
const totalAssets = computed(() => (parseFloat(balance.value) + parseFloat(giftAmount.value) + parseFloat(commission.value)).toFixed(2))

const handleRecharge = async () => {
  const amount = parseFloat(rechargeAmount.value)
  if (!amount || amount <= 0) return
  recharging.value = true
  try {
    const res = await userAPI.rechargeWallet({ amount })
    const data = res.data || res
    showRecharge.value = false
    rechargeAmount.value = ''
    if (data.order_no) {
      router.push('/payment?order=' + data.order_no)
    }
  } catch (e) {
    alert(e.response?.data?.message || t('components.error.unknown'))
  } finally {
    recharging.value = false
  }
}

onMounted(async () => {
  try {
    const res = await userAPI.getBalanceLog()
    logs.value = res.data || res || []
  } catch (e) { /* empty */ }
})
</script>
