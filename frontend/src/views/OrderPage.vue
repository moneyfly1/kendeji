<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('components.menu.order') }}</h1>

    <div class="rose-shell overflow-hidden">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <!-- Table -->
        <div class="overflow-x-auto">
          <table v-if="orders.length" class="w-full text-sm">
            <thead>
              <tr class="border-b border-primary/10 dark:border-white/5">
                <th class="text-left px-5 py-3 font-semibold text-muted-foreground">{{ t('order.orderNumber') }}</th>
                <th class="text-left px-5 py-3 font-semibold text-muted-foreground">{{ t('order.plan') }}</th>
                <th class="text-left px-5 py-3 font-semibold text-muted-foreground">{{ t('order.amount') }}</th>
                <th class="text-left px-5 py-3 font-semibold text-muted-foreground">{{ t('order.status') }}</th>
                <th class="text-left px-5 py-3 font-semibold text-muted-foreground">{{ t('order.createdAt') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="order in orders" :key="order.id" class="border-b border-primary/5 dark:border-white/3 hover:bg-primary/3 dark:hover:bg-white/3 transition-colors">
                <td class="px-5 py-3 font-mono text-xs">{{ order.order_no }}</td>
                <td class="px-5 py-3">{{ order.plan_name }}</td>
                <td class="px-5 py-3 font-semibold">¥{{ Number(order.amount).toFixed(2) }}</td>
                <td class="px-5 py-3">
                  <span :class="statusClass(order.status)">{{ statusText(order.status) }}</span>
                </td>
                <td class="px-5 py-3 text-muted-foreground">{{ order.created_at }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-if="!orders.length" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import EmptyState from '@/components/EmptyState.vue'
import { orderAPI } from '@/api'

const { t } = useI18n()
const orders = ref([])

const statusText = (s) => {
  const map = { 'pending': t('order.pending'), 'paid': t('order.paid'), 'cancelled': t('order.cancelled'), 'completed': t('order.completed') }
  return map[s] || s || t('dashboard.unknown')
}

const statusClass = (s) => {
  const base = 'px-2.5 py-0.5 rounded-full text-xs font-medium'
  if (s === 'paid' || s === 'completed') return `${base} bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-400`
  if (s === 'cancelled') return `${base} bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-400`
  return `${base} bg-yellow-100 dark:bg-yellow-900/30 text-yellow-700 dark:text-yellow-400`
}

onMounted(async () => {
  try {
    const res = await orderAPI.getList()
    orders.value = res.data || res || []
  } catch (e) { /* empty */ }
})
</script>
