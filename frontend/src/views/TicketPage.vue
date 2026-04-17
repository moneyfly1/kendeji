<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
      <h1 class="text-2xl font-display font-bold">{{ t('components.menu.ticket') }}</h1>
      <button @click="showCreate = true" class="px-5 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light hover:shadow-rose transition-all duration-300">
        {{ t('ticket.createTicket') }}
      </button>
    </div>

    <!-- Filters -->
    <div class="flex flex-col sm:flex-row gap-3">
      <div class="flex-1">
        <input v-model="search" type="text" class="filter-input w-full" :placeholder="t('ticket.title')" />
      </div>
      <select v-model="statusFilter" class="filter-input">
        <option value="">{{ t('ticket.status.0') }}</option>
        <option value="1">{{ t('ticket.status.1') }}</option>
        <option value="2">{{ t('ticket.status.2') }}</option>
        <option value="3">{{ t('ticket.status.3') }}</option>
        <option value="4">{{ t('ticket.status.4') }}</option>
      </select>
    </div>

    <!-- Ticket list -->
    <div v-if="filteredTickets.length" class="space-y-3">
      <div v-for="ticket in filteredTickets" :key="ticket.id" @click="openTicket(ticket)" class="rose-shell p-5 hover:shadow-rose-light transition-all duration-200 cursor-pointer">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <h3 class="font-semibold text-sm mb-1">{{ ticket.subject }}</h3>
              <p class="text-xs text-muted-foreground line-clamp-1">#{{ ticket.id }} · {{ formatDate(ticket.created_at) }}</p>
            </div>
            <div class="flex items-center gap-3 ml-4 flex-shrink-0">
              <span :class="statusClass(ticket.status)">{{ t(`ticket.status.${ticket.status}`) }}</span>
              <span class="text-xs text-muted-foreground whitespace-nowrap hidden sm:inline">{{ formatDate(ticket.updated_at) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
    <EmptyState v-else />

    <!-- Create Ticket Modal -->
    <div v-if="showCreate" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4" @click.self="showCreate = false">
      <div class="rose-shell p-6 w-full max-w-lg">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="flex items-start justify-between mb-4">
            <h2 class="font-display font-bold text-lg">{{ t('ticket.createTicket') }}</h2>
            <button @click="showCreate = false" class="p-1 rounded-lg hover:bg-primary/5 transition-colors">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
          </div>
          <form @submit.prevent="createTicket" class="space-y-4">
            <div>
              <label class="block text-sm font-medium mb-1.5">{{ t('ticket.title') }}</label>
              <input v-model="newTicket.title" type="text" required class="form-input" />
            </div>
            <div>
              <label class="block text-sm font-medium mb-1.5">{{ t('ticket.description') }}</label>
              <textarea v-model="newTicket.description" rows="4" required class="form-input resize-none"></textarea>
            </div>
            <div class="flex gap-3">
              <button type="button" @click="showCreate = false" class="flex-1 py-2.5 rounded-xl border border-primary/20 text-sm font-medium hover:bg-primary/5 transition-colors">{{ t('ticket.cancel') }}</button>
              <button type="submit" class="flex-1 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light">{{ t('ticket.submit') }}</button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- Ticket Detail Modal -->
    <div v-if="showDetail" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4" @click.self="showDetail = false">
      <div class="rose-shell p-0 w-full max-w-2xl max-h-[85vh] flex flex-col">
        <div class="rose-grid"></div>
        <div class="relative z-10 flex flex-col h-full">
          <!-- Header -->
          <div class="flex items-start justify-between p-5 pb-3 border-b border-primary/8 dark:border-white/8">
            <div class="flex-1 min-w-0 pr-4">
              <h2 class="font-display font-bold text-lg leading-snug">{{ currentTicket?.subject }}</h2>
              <div class="flex items-center gap-3 mt-2">
                <span class="text-xs text-muted-foreground">#{{ currentTicket?.id }}</span>
                <span :class="statusClass(currentTicket?.status)">{{ t(`ticket.status.${currentTicket?.status}`) }}</span>
                <span class="text-xs text-muted-foreground">{{ formatDate(currentTicket?.created_at) }}</span>
              </div>
            </div>
            <div class="flex items-center gap-2 flex-shrink-0">
              <button v-if="currentTicket?.status !== 4" @click="closeTicket" class="px-3 py-1.5 rounded-lg border border-red-200 dark:border-red-800 text-xs font-medium text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors">
                {{ t('ticket.close') }}
              </button>
              <button @click="showDetail = false" class="p-1.5 rounded-lg hover:bg-primary/5 transition-colors">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
              </button>
            </div>
          </div>

          <!-- Messages -->
          <div ref="msgContainer" class="flex-1 overflow-y-auto p-5 space-y-4">
            <div v-if="detailLoading" class="flex items-center justify-center py-12">
              <div class="w-6 h-6 border-2 border-primary/30 border-t-primary rounded-full animate-spin"></div>
            </div>
            <template v-else>
              <div v-for="(msg, idx) in messages" :key="idx" :class="['flex', msg.is_admin ? 'justify-start' : 'justify-end']">
                <div :class="['max-w-[80%] rounded-2xl px-4 py-3', msg.is_admin ? 'bg-primary/5 dark:bg-white/5 rounded-tl-sm' : 'bg-gradient-to-br from-primary to-rose-500 text-white rounded-tr-sm']">
                  <div class="flex items-center gap-2 mb-1">
                    <span :class="['text-xs font-medium', msg.is_admin ? 'text-primary' : 'text-white/80']">{{ msg.is_admin ? '客服' : '我' }}</span>
                    <span :class="['text-xs', msg.is_admin ? 'text-muted-foreground' : 'text-white/60']">{{ formatDate(msg.created_at) }}</span>
                  </div>
                  <div class="text-sm leading-relaxed whitespace-pre-wrap">{{ msg.content }}</div>
                </div>
              </div>
              <div v-if="!messages.length" class="text-center text-sm text-muted-foreground py-8">暂无消息</div>
            </template>
          </div>

          <!-- Reply input -->
          <div v-if="currentTicket?.status !== 4" class="p-4 border-t border-primary/8 dark:border-white/8">
            <form @submit.prevent="sendReply" class="flex gap-3">
              <input v-model="replyText" type="text" placeholder="输入回复内容..." class="form-input flex-1" required />
              <button type="submit" :disabled="!replyText.trim() || sending" class="px-5 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light disabled:opacity-50 disabled:cursor-not-allowed transition-all">
                {{ sending ? '...' : t('ticket.submit') }}
              </button>
            </form>
          </div>
          <div v-else class="p-4 border-t border-primary/8 dark:border-white/8 text-center text-sm text-muted-foreground">
            工单已关闭
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import EmptyState from '@/components/EmptyState.vue'
import { ticketAPI } from '@/api'

const { t } = useI18n()

const search = ref('')
const statusFilter = ref('')
const showCreate = ref(false)
const showDetail = ref(false)
const newTicket = ref({ title: '', description: '' })
const tickets = ref([])
const currentTicket = ref(null)
const messages = ref([])
const replyText = ref('')
const detailLoading = ref(false)
const sending = ref(false)
const msgContainer = ref(null)

const filteredTickets = computed(() => {
  return tickets.value.filter(ticket => {
    const matchSearch = !search.value || ticket.subject.toLowerCase().includes(search.value.toLowerCase())
    const matchStatus = !statusFilter.value || String(ticket.status) === statusFilter.value
    return matchSearch && matchStatus
  })
})

const formatDate = (d) => {
  if (!d) return ''
  return d.length > 16 ? d.slice(0, 16).replace('T', ' ') : d
}

const statusClass = (s) => {
  const base = 'px-2.5 py-0.5 rounded-full text-xs font-medium whitespace-nowrap'
  if (s === 3) return `${base} bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-400`
  if (s === 4) return `${base} bg-gray-100 dark:bg-gray-800 text-gray-600 dark:text-gray-400`
  if (s === 1) return `${base} bg-yellow-100 dark:bg-yellow-900/30 text-yellow-700 dark:text-yellow-400`
  return `${base} bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400`
}

const scrollToBottom = () => {
  nextTick(() => {
    if (msgContainer.value) msgContainer.value.scrollTop = msgContainer.value.scrollHeight
  })
}

const openTicket = async (ticket) => {
  showDetail.value = true
  currentTicket.value = { ...ticket }
  messages.value = []
  detailLoading.value = true
  try {
    const res = await ticketAPI.getDetail(ticket.id)
    const data = res.data || res
    currentTicket.value = data
    messages.value = data.messages || data.replies || []
    // If the first message is the ticket content itself, ensure it's included
    if (messages.value.length === 0 && data.content) {
      messages.value = [{ content: data.content, is_admin: false, created_at: data.created_at }]
    }
    scrollToBottom()
  } catch (e) {
    messages.value = []
  } finally {
    detailLoading.value = false
  }
}

const sendReply = async () => {
  if (!replyText.value.trim() || sending.value) return
  sending.value = true
  try {
    await ticketAPI.sendMessage(currentTicket.value.id, { content: replyText.value })
    messages.value.push({ content: replyText.value, is_admin: false, created_at: new Date().toISOString() })
    replyText.value = ''
    scrollToBottom()
    // Refresh to get server state
    const res = await ticketAPI.getDetail(currentTicket.value.id)
    const data = res.data || res
    currentTicket.value = data
    messages.value = data.messages || data.replies || []
    if (messages.value.length === 0 && data.content) {
      messages.value = [{ content: data.content, is_admin: false, created_at: data.created_at }]
    }
    scrollToBottom()
  } catch (e) {
    alert(e.response?.data?.message || '发送失败')
  } finally {
    sending.value = false
  }
}

const closeTicket = async () => {
  if (!confirm('确定要关闭此工单吗？')) return
  try {
    await ticketAPI.close(currentTicket.value.id)
    currentTicket.value.status = 4
    await loadTickets()
  } catch (e) {
    alert(e.response?.data?.message || '关闭失败')
  }
}

const createTicket = async () => {
  try {
    await ticketAPI.create({ subject: newTicket.value.title, content: newTicket.value.description })
    showCreate.value = false
    newTicket.value = { title: '', description: '' }
    await loadTickets()
  } catch (e) {
    alert(e.response?.data?.message || '创建失败')
  }
}

const loadTickets = async () => {
  try {
    const res = await ticketAPI.getList()
    tickets.value = res.data || res || []
  } catch (e) { /* empty */ }
}

onMounted(loadTickets)
</script>

<style scoped>
.form-input,
.filter-input {
  @apply px-4 py-2.5 rounded-xl border text-sm transition-all;
  @apply focus:outline-none;
  border-color: oklch(0.64 0.16 11 / 0.12);
  background: rgb(255 255 255 / 0.8);
  backdrop-filter: blur(12px);
}
.form-input:focus,
.filter-input:focus {
  box-shadow: 0 0 0 2px oklch(0.64 0.16 11 / 0.3);
  border-color: oklch(0.64 0.16 11 / 0.3);
}
:is(.dark) .form-input,
:is(.dark) .filter-input {
  border-color: rgb(255 255 255 / 0.08);
  background: rgb(255 255 255 / 0.05);
}
</style>
