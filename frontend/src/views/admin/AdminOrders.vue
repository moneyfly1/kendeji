<template>
  <div class="space-y-4">
    <div class="flex items-center gap-3">
      <select v-model="statusFilter" @change="page = 1; loadOrders()" class="admin-input">
        <option value="">全部状态</option>
        <option value="pending">待支付</option>
        <option value="paid">已支付</option>
        <option value="cancelled">已取消</option>
        <option value="completed">已完成</option>
      </select>
    </div>

    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">订单号</th>
            <th class="admin-th">用户</th>
            <th class="admin-th">套餐</th>
            <th class="admin-th">金额</th>
            <th class="admin-th">支付方式</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">创建时间</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="o in orders" :key="o.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td font-mono text-xs">{{ o.order_no }}</td>
            <td class="admin-td">{{ o.user_email || 'ID:' + o.user_id }}</td>
            <td class="admin-td">{{ o.plan_name || 'ID:' + o.plan_id }}</td>
            <td class="admin-td text-primary font-medium">¥{{ Number(o.amount).toFixed(2) }}</td>
            <td class="admin-td">{{ o.payment_method || '-' }}</td>
            <td class="admin-td">
              <span :class="statusClass(o.status)" class="px-1.5 py-0.5 rounded text-xs">{{ statusMap[o.status] || o.status }}</span>
            </td>
            <td class="admin-td text-xs text-gray-400">{{ o.created_at?.slice(0, 16) }}</td>
            <td class="admin-td">
              <button v-if="o.status === 'pending'" @click="markPaid(o)" class="text-green-500 text-xs mr-1">标记已付</button>
              <button v-if="o.status === 'pending'" @click="cancelOrder(o)" class="text-red-500 text-xs">取消</button>
              <span v-if="o.status !== 'pending'" class="text-gray-400 text-xs">-</span>
            </td>
          </tr>
          <tr v-if="!orders.length"><td colspan="8" class="admin-td text-center text-gray-400">暂无订单</td></tr>
        </tbody>
      </table>
    </div>

    <div class="flex items-center justify-between text-sm text-gray-500">
      <span>共 {{ total }} 条</span>
      <div class="flex gap-2">
        <button @click="page > 1 && (page--, loadOrders())" :disabled="page <= 1" class="admin-btn-sm">上一页</button>
        <span class="px-2 py-1">{{ page }} / {{ totalPages }}</span>
        <button @click="page < totalPages && (page++, loadOrders())" :disabled="page >= totalPages" class="admin-btn-sm">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const orders = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 15
const statusFilter = ref('')

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const statusMap = { pending: '待支付', paid: '已支付', cancelled: '已取消', completed: '已完成' }

function statusClass(s) {
  return { pending: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400', paid: 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400', cancelled: 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400', completed: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400' }[s] || 'bg-gray-100 text-gray-600'
}

async function loadOrders() {
  try {
    const res = await adminAPI.getOrders({ page: page.value, page_size: pageSize, status: statusFilter.value })
    orders.value = res.data || []
    total.value = res.total || 0
  } catch (e) { console.error(e) }
}

async function markPaid(o) {
  if (!confirm(`确定将订单 ${o.order_no} 标记为已支付？`)) return
  try { await adminAPI.updateOrder(o.id, { status: 'paid' }); loadOrders() } catch (e) { alert('操作失败') }
}

async function cancelOrder(o) {
  if (!confirm(`确定取消订单 ${o.order_no}？`)) return
  try { await adminAPI.updateOrder(o.id, { status: 'cancelled' }); loadOrders() } catch (e) { alert('操作失败') }
}

onMounted(loadOrders)
</script>
