<template>
  <div class="space-y-6">
    <!-- Stats Grid -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
      <div v-for="s in statCards" :key="s.label" class="bg-white dark:bg-gray-900 rounded-xl p-4 border border-gray-200 dark:border-gray-800 relative overflow-hidden">
        <div class="flex items-center justify-between">
          <div>
            <div class="text-xs text-gray-500 mb-1">{{ s.label }}</div>
            <div class="text-2xl font-bold" :class="s.color">{{ s.value }}</div>
          </div>
          <div class="text-2xl opacity-20">{{ s.icon }}</div>
        </div>
        <div v-if="s.sub" class="text-[10px] text-gray-400 mt-1">{{ s.sub }}</div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
      <router-link v-for="a in actions" :key="a.to" :to="a.to" class="bg-white dark:bg-gray-900 rounded-xl p-4 border border-gray-200 dark:border-gray-800 hover:border-primary/30 hover:shadow-sm transition-all text-center group">
        <div class="text-2xl mb-1 group-hover:scale-110 transition-transform">{{ a.icon }}</div>
        <div class="text-sm font-medium">{{ a.label }}</div>
      </router-link>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Recent Orders -->
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800">
        <div class="px-4 py-3 border-b border-gray-200 dark:border-gray-800 flex items-center justify-between">
          <span class="font-medium text-sm">最近订单</span>
          <router-link to="/admin/orders" class="text-xs text-primary hover:underline">查看全部</router-link>
        </div>
        <div v-if="loadingOrders" class="p-8 text-center text-sm text-gray-400">加载中...</div>
        <div v-else-if="recentOrders.length === 0" class="p-8 text-center text-sm text-gray-400">暂无订单</div>
        <div v-else class="divide-y divide-gray-100 dark:divide-gray-800">
          <div v-for="o in recentOrders" :key="o.id" class="px-4 py-3 flex items-center justify-between text-sm hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <div class="flex-1 min-w-0">
              <div class="font-mono text-xs text-gray-500 truncate">{{ o.order_no }}</div>
              <div class="text-xs text-gray-400 mt-0.5">{{ o.user_email || 'ID:' + o.user_id }}</div>
            </div>
            <div class="text-right ml-3">
              <div class="font-medium text-primary">¥{{ Number(o.amount).toFixed(2) }}</div>
              <span class="text-[10px] px-1.5 py-0.5 rounded-full" :class="orderStatusClass(o.status)">{{ orderStatusText(o.status) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Recent Tickets -->
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800">
        <div class="px-4 py-3 border-b border-gray-200 dark:border-gray-800 flex items-center justify-between">
          <span class="font-medium text-sm">待处理工单</span>
          <router-link to="/admin/tickets" class="text-xs text-primary hover:underline">查看全部</router-link>
        </div>
        <div v-if="loadingTickets" class="p-8 text-center text-sm text-gray-400">加载中...</div>
        <div v-else-if="recentTickets.length === 0" class="p-8 text-center text-sm text-gray-400">暂无待处理工单 🎉</div>
        <div v-else class="divide-y divide-gray-100 dark:divide-gray-800">
          <div v-for="t in recentTickets" :key="t.id" class="px-4 py-3 flex items-center justify-between text-sm hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <div class="flex-1 min-w-0">
              <div class="font-medium truncate">{{ t.subject }}</div>
              <div class="text-xs text-gray-400 mt-0.5">{{ t.user_email || 'ID:' + t.user_id }} · {{ t.created_at?.slice(0, 16) }}</div>
            </div>
            <span class="text-[10px] px-1.5 py-0.5 rounded-full ml-2" :class="ticketStatusClass(t.status)">{{ ticketStatusText(t.status) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Server Status -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800">
      <div class="px-4 py-3 border-b border-gray-200 dark:border-gray-800 flex items-center justify-between">
        <span class="font-medium text-sm">节点状态</span>
        <router-link to="/admin/servers" class="text-xs text-primary hover:underline">管理节点</router-link>
      </div>
      <div v-if="loadingServers" class="p-8 text-center text-sm text-gray-400">加载中...</div>
      <div v-else-if="servers.length === 0" class="p-8 text-center text-sm text-gray-400">暂无节点</div>
      <div v-else class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3 p-4">
        <div v-for="sv in servers.slice(0, 8)" :key="sv.id" class="flex items-center gap-2 p-2 rounded-lg border border-gray-100 dark:border-gray-800">
          <div class="w-2 h-2 rounded-full shrink-0" :class="sv.status === 'online' ? 'bg-green-500' : 'bg-red-400'"></div>
          <div class="min-w-0 flex-1">
            <div class="text-xs font-medium truncate">{{ sv.name }}</div>
            <div class="text-[10px] text-gray-400">{{ sv.host }}:{{ sv.port }}</div>
          </div>
          <span v-if="sv.line_type && sv.line_type !== 'normal'" class="text-[9px] px-1 py-0.5 rounded bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400 shrink-0">{{ lineLabel(sv.line_type) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const stats = ref(null)
const recentOrders = ref([])
const recentTickets = ref([])
const servers = ref([])
const loadingOrders = ref(true)
const loadingTickets = ref(true)
const loadingServers = ref(true)

const statCards = computed(() => {
  if (!stats.value) return Array(8).fill({ label: '加载中', value: '-', color: '', icon: '📊' })
  const s = stats.value
  return [
    { label: '总用户数', value: s.total_users, color: 'text-blue-600', icon: '👥', sub: `今日 +${s.today_new_users || 0}` },
    { label: '活跃订阅', value: s.active_subscriptions, color: 'text-emerald-600', icon: '✅' },
    { label: '总收入', value: '¥' + Number(s.total_revenue || 0).toFixed(2), color: 'text-primary', icon: '💰', sub: `今日 ¥${Number(s.today_revenue || 0).toFixed(2)}` },
    { label: '待处理订单', value: s.pending_orders, color: s.pending_orders > 0 ? 'text-yellow-600' : 'text-gray-400', icon: '📋' },
    { label: '在线节点', value: `${s.online_servers || 0}/${s.total_servers || 0}`, color: 'text-cyan-600', icon: '🖥️' },
    { label: '待处理工单', value: s.open_tickets, color: s.open_tickets > 0 ? 'text-red-500' : 'text-gray-400', icon: '🎫' },
    { label: '月收入', value: '¥' + Number(s.month_revenue || 0).toFixed(2), color: 'text-purple-600', icon: '📈' },
    { label: '总订单数', value: s.total_orders || 0, color: 'text-indigo-600', icon: '📦' },
  ]
})

const actions = [
  { icon: '👥', label: '用户管理', to: '/admin/users' },
  { icon: '📦', label: '套餐管理', to: '/admin/plans' },
  { icon: '🖥️', label: '节点管理', to: '/admin/servers' },
  { icon: '⚙️', label: '系统配置', to: '/admin/config' },
]

const orderStatusText = (s) => ({ pending: '待支付', paid: '已支付', completed: '已完成', cancelled: '已取消' }[s] || s)
const orderStatusClass = (s) => ({
  pending: 'bg-yellow-50 text-yellow-600 dark:bg-yellow-900/30 dark:text-yellow-400',
  paid: 'bg-green-50 text-green-600 dark:bg-green-900/30 dark:text-green-400',
  completed: 'bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400',
  cancelled: 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400',
}[s] || 'bg-gray-100 text-gray-500')

const ticketStatusText = (s) => ({ open: '待处理', replied: '已回复', closed: '已关闭' }[s] || s)
const ticketStatusClass = (s) => ({
  open: 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-400',
  replied: 'bg-blue-50 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400',
  closed: 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400',
}[s] || 'bg-gray-100 text-gray-500')

const lineLabel = (t) => ({ iplc: 'IPLC', iepl: 'IEPL', relay: '中转' }[t] || t)

onMounted(async () => {
  // Load dashboard stats
  adminAPI.getDashboard().then(res => { stats.value = res.data }).catch(() => {})

  // Load recent orders
  adminAPI.getOrders().then(res => {
    recentOrders.value = (res.data || []).slice(0, 5)
  }).catch(() => {}).finally(() => { loadingOrders.value = false })

  // Load recent tickets
  adminAPI.getTickets().then(res => {
    recentTickets.value = (res.data || []).filter(t => t.status !== 'closed').slice(0, 5)
  }).catch(() => {}).finally(() => { loadingTickets.value = false })

  // Load servers
  adminAPI.getServers().then(res => {
    servers.value = res.data || []
  }).catch(() => {}).finally(() => { loadingServers.value = false })
})
</script>
