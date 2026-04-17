<template>
  <div class="space-y-4">
    <div class="flex items-center gap-3">
      <select v-model="statusFilter" @change="page = 1; loadTickets()" class="admin-input">
        <option value="">全部状态</option>
        <option value="open">待处理</option>
        <option value="replied">已回复</option>
        <option value="closed">已关闭</option>
      </select>
      <span class="text-sm text-gray-500">共 {{ total }} 条</span>
    </div>

    <!-- Ticket List -->
    <div v-if="!selectedTicket" class="space-y-2">
      <div v-for="t in tickets" :key="t.id" @click="openTicket(t)" class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 cursor-pointer hover:border-primary/30 transition-colors">
        <div class="flex items-start justify-between">
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 mb-1">
              <span :class="ticketStatusClass(t.status)" class="px-1.5 py-0.5 rounded text-xs">{{ ticketStatusMap[t.status] }}</span>
              <span class="font-medium text-sm truncate">{{ t.subject }}</span>
            </div>
            <div class="text-xs text-gray-400">{{ t.user_email || 'User #' + t.user_id }} · {{ t.created_at?.slice(0, 16) }}</div>
          </div>
          <svg class="w-4 h-4 text-gray-400 shrink-0 mt-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
        </div>
      </div>
      <div v-if="!tickets.length" class="text-center text-gray-400 py-8">暂无工单</div>

      <div class="flex items-center justify-between text-sm text-gray-500">
        <div></div>
        <div class="flex gap-2">
          <button @click="page > 1 && (page--, loadTickets())" :disabled="page <= 1" class="admin-btn-sm">上一页</button>
          <span class="px-2 py-1">{{ page }}</span>
          <button @click="tickets.length >= pageSize && (page++, loadTickets())" :disabled="tickets.length < pageSize" class="admin-btn-sm">下一页</button>
        </div>
      </div>
    </div>

    <!-- Ticket Detail -->
    <div v-else class="space-y-4">
      <button @click="selectedTicket = null" class="admin-btn-sm flex items-center gap-1">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7"/></svg>
        返回列表
      </button>

      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4">
        <div class="flex items-center justify-between mb-3">
          <div>
            <h3 class="font-bold">{{ selectedTicket.subject }}</h3>
            <div class="text-xs text-gray-400 mt-1">{{ selectedTicket.user_email }} · {{ selectedTicket.created_at?.slice(0, 16) }}</div>
          </div>
          <div class="flex items-center gap-2">
            <span :class="ticketStatusClass(selectedTicket.status)" class="px-2 py-1 rounded text-xs">{{ ticketStatusMap[selectedTicket.status] }}</span>
            <button v-if="selectedTicket.status !== 'closed'" @click="closeTicket" class="text-red-500 text-xs hover:text-red-600">关闭工单</button>
          </div>
        </div>

        <!-- Messages -->
        <div class="space-y-3 mt-4 max-h-[50vh] overflow-y-auto">
          <div v-for="m in messages" :key="m.id" :class="m.is_admin ? 'ml-8' : 'mr-8'">
            <div :class="m.is_admin ? 'bg-primary/10 border-primary/20' : 'bg-gray-50 dark:bg-gray-800 border-gray-200 dark:border-gray-700'" class="rounded-lg p-3 border">
              <div class="flex items-center gap-2 mb-1">
                <span class="text-xs font-medium" :class="m.is_admin ? 'text-primary' : 'text-gray-600 dark:text-gray-300'">{{ m.is_admin ? '管理员' : '用户' }}</span>
                <span class="text-xs text-gray-400">{{ m.created_at?.slice(0, 16) }}</span>
              </div>
              <div class="text-sm whitespace-pre-wrap">{{ m.content }}</div>
            </div>
          </div>
        </div>

        <!-- Reply -->
        <div v-if="selectedTicket.status !== 'closed'" class="mt-4 flex gap-2">
          <textarea v-model="replyContent" class="admin-input flex-1" rows="2" placeholder="输入回复内容..."></textarea>
          <button @click="sendReply" class="admin-btn self-end" :disabled="!replyContent.trim() || replying">{{ replying ? '发送中...' : '回复' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminAPI } from '@/api'

const tickets = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 15
const statusFilter = ref('')
const selectedTicket = ref(null)
const messages = ref([])
const replyContent = ref('')
const replying = ref(false)

const ticketStatusMap = { open: '待处理', replied: '已回复', closed: '已关闭' }
function ticketStatusClass(s) {
  return { open: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400', replied: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400', closed: 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400' }[s] || ''
}

async function loadTickets() {
  try {
    const res = await adminAPI.getTickets({ page: page.value, page_size: pageSize, status: statusFilter.value })
    tickets.value = res.data || []
    total.value = res.total || 0
  } catch (e) { console.error(e) }
}

async function openTicket(t) {
  try {
    const res = await adminAPI.getTicketDetail(t.id)
    selectedTicket.value = res.data || t
    messages.value = res.data?.messages || []
    replyContent.value = ''
  } catch (e) { console.error(e) }
}

async function sendReply() {
  if (!replyContent.value.trim()) return
  replying.value = true
  try {
    await adminAPI.replyTicket(selectedTicket.value.id, { content: replyContent.value })
    await openTicket(selectedTicket.value)
  } catch (e) { alert('回复失败') }
  replying.value = false
}

async function closeTicket() {
  if (!confirm('确定关闭此工单？')) return
  try {
    await adminAPI.closeTicket(selectedTicket.value.id)
    selectedTicket.value.status = 'closed'
    loadTickets()
  } catch (e) { alert('操作失败') }
}

onMounted(loadTickets)
</script>
