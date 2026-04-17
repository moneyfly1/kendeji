<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">邮件队列</h2>
      <div class="flex gap-2">
        <select v-model="filterStatus" @change="loadQueue" class="admin-input text-sm">
          <option value="">全部状态</option>
          <option value="pending">待发送</option>
          <option value="sent">已发送</option>
          <option value="failed">失败</option>
        </select>
      </div>
    </div>

    <!-- 统计卡片 -->
    <div class="grid grid-cols-3 gap-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 text-center">
        <div class="text-2xl font-bold text-yellow-500">{{ stats.pending || 0 }}</div>
        <div class="text-xs text-gray-400 mt-1">待发送</div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 text-center">
        <div class="text-2xl font-bold text-green-500">{{ stats.sent || 0 }}</div>
        <div class="text-xs text-gray-400 mt-1">已发送</div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 text-center">
        <div class="text-2xl font-bold text-red-500">{{ stats.failed || 0 }}</div>
        <div class="text-xs text-gray-400 mt-1">失败</div>
      </div>
    </div>

    <!-- 邮件列表 -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-hidden">
      <div v-if="loading" class="p-8 text-center text-gray-400">加载中...</div>
      <div v-else-if="list.length === 0" class="p-8 text-center text-gray-400">暂无邮件记录</div>
      <table v-else class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800 text-gray-500 text-xs">
          <tr>
            <th class="px-4 py-3 text-left">收件人</th>
            <th class="px-4 py-3 text-left">主题</th>
            <th class="px-4 py-3 text-left">类型</th>
            <th class="px-4 py-3 text-left">状态</th>
            <th class="px-4 py-3 text-left">时间</th>
            <th class="px-4 py-3 text-left">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100 dark:divide-gray-800">
          <tr v-for="item in list" :key="item.id" class="hover:bg-gray-50 dark:hover:bg-gray-800/50">
            <td class="px-4 py-3 truncate max-w-[160px]">{{ item.to_email }}</td>
            <td class="px-4 py-3 truncate max-w-[200px]">{{ item.subject }}</td>
            <td class="px-4 py-3"><span class="px-2 py-0.5 rounded text-xs bg-gray-100 dark:bg-gray-800">{{ typeLabel(item.email_type) }}</span></td>
            <td class="px-4 py-3">
              <span :class="statusClass(item.status)" class="px-2 py-0.5 rounded text-xs">{{ statusLabel(item.status) }}</span>
            </td>
            <td class="px-4 py-3 text-gray-400 text-xs">{{ item.created_at }}</td>
            <td class="px-4 py-3">
              <button v-if="item.status === 'failed'" @click="retryEmail(item.id)" class="text-xs text-primary hover:underline">重试</button>
            </td>
          </tr>
        </tbody>
      </table>
      <!-- 分页 -->
      <div v-if="total > pageSize" class="flex justify-center gap-2 p-4 border-t border-gray-100 dark:border-gray-800">
        <button @click="page > 1 && (page--, loadQueue())" :disabled="page <= 1" class="admin-btn-secondary text-xs px-3 py-1">上一页</button>
        <span class="text-xs text-gray-400 leading-7">{{ page }} / {{ Math.ceil(total / pageSize) }}</span>
        <button @click="page < Math.ceil(total / pageSize) && (page++, loadQueue())" :disabled="page >= Math.ceil(total / pageSize)" class="admin-btn-secondary text-xs px-3 py-1">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminAPI } from '../../api'

const list = ref([])
const stats = ref({ pending: 0, sent: 0, failed: 0 })
const loading = ref(false)
const filterStatus = ref('')
const page = ref(1)
const pageSize = 20
const total = ref(0)

const typeLabels = {
  welcome: '欢迎', order_paid: '支付成功', subscription_info: '订阅信息',
  subscription_reset: '订阅重置', password_changed: '密码修改',
  expiry_reminder_7: '7天到期', expiry_reminder_3: '3天到期', expiry_reminder_1: '1天到期',
  expiry_expired: '已过期', verification: '验证码', general: '通用',
}
function typeLabel(t) { return typeLabels[t] || t }
function statusLabel(s) { return { pending: '待发送', sent: '已发送', failed: '失败' }[s] || s }
function statusClass(s) {
  return { pending: 'bg-yellow-100 text-yellow-700', sent: 'bg-green-100 text-green-700', failed: 'bg-red-100 text-red-700' }[s] || 'bg-gray-100'
}

async function loadQueue() {
  loading.value = true
  try {
    const res = await adminAPI.getEmailQueue({ status: filterStatus.value, page: page.value, page_size: pageSize })
    const data = res.data || {}
    list.value = data.list || []
    total.value = data.total || 0
    stats.value = data.stats || { pending: 0, sent: 0, failed: 0 }
  } catch (e) { console.error(e) }
  loading.value = false
}

async function retryEmail(id) {
  try {
    await adminAPI.retryEmail(id)
    loadQueue()
  } catch (e) { alert('重试失败') }
}

onMounted(loadQueue)
</script>
