<template>
  <div class="space-y-4">
    <!-- Search -->
    <div class="flex items-center gap-3 flex-wrap">
      <input v-model="search" @keyup.enter="loadData" placeholder="搜索邮箱或订阅地址..." class="admin-input flex-1 min-w-[200px]" />
      <select v-model="statusFilter" @change="loadData" class="admin-input">
        <option value="">全部状态</option>
        <option value="active">有效</option>
        <option value="expired">已过期</option>
      </select>
      <button @click="loadData" class="admin-btn">搜索</button>
      <button @click="search='';statusFilter='';loadData()" class="admin-btn-secondary">重置</button>
      <button @click="createSub" class="admin-btn">+ 新建订阅</button>
    </div>

    <!-- Table -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-xs">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">用户邮箱</th>
            <th class="admin-th">结束时间</th>
            <th class="admin-th">二维码</th>
            <th class="admin-th">通用订阅</th>
            <th class="admin-th">添加时间</th>
            <th class="admin-th text-center">在线</th>
            <th class="admin-th text-center">最大设备数</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in list" :key="s.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <!-- 用户邮箱 -->
            <td class="admin-td">
              <div class="max-w-[180px]">
                <div class="truncate font-medium">{{ s.email }}</div>
                <button @click="editSub(s)" class="text-primary text-[10px] hover:underline">详情</button>
              </div>
            </td>
            <!-- 结束时间 + 快捷按钮 -->
            <td class="admin-td">
              <div class="text-xs mb-1">{{ s.expired_at?.slice(0, 10) }}</div>
              <div class="flex gap-1">
                <button @click="extend(s, 180)" class="px-1.5 py-0.5 rounded text-[10px] bg-green-100 text-green-700 hover:bg-green-200">+半年</button>
                <button @click="extend(s, 365)" class="px-1.5 py-0.5 rounded text-[10px] bg-blue-100 text-blue-700 hover:bg-blue-200">+一年</button>
                <button @click="extend(s, 730)" class="px-1.5 py-0.5 rounded text-[10px] bg-purple-100 text-purple-700 hover:bg-purple-200">+两年</button>
              </div>
            </td>
            <td class="admin-td">
              <img v-if="s.subscription_url" :src="qrUrl(s.subscription_url)" class="w-12 h-12 rounded cursor-pointer" @click="showQR(s)" />
              <span v-else class="text-gray-300">-</span>
            </td>
            <td class="admin-td">
              <div v-if="s.subscription_url" class="max-w-[200px] truncate font-mono text-[10px] text-gray-500 cursor-pointer" @click="copy(s.subscription_url)" title="点击复制">{{ s.subscription_url }}</div>
              <span v-else class="text-gray-300">-</span>
            </td>
            <td class="admin-td text-gray-400">{{ s.created_at?.slice(0, 16) }}</td>
            <td class="admin-td text-center">
              <span :class="s.current_devices > 0 ? 'text-green-500 font-bold' : 'text-gray-300'">{{ s.current_devices || 0 }}</span>
            </td>
            <td class="admin-td">
              <div class="flex items-center justify-center gap-1">
                <button @click="adjustDevice(s, -1)" class="w-5 h-5 rounded bg-gray-100 dark:bg-gray-800 text-gray-500 hover:bg-gray-200 text-[10px]">-</button>
                <span class="w-6 text-center font-bold">{{ s.device_limit <= 0 ? '∞' : s.device_limit }}</span>
                <button @click="adjustDevice(s, 1)" class="w-5 h-5 rounded bg-gray-100 dark:bg-gray-800 text-gray-500 hover:bg-gray-200 text-[10px]">+</button>
              </div>
              <div class="flex justify-center gap-0.5 mt-1">
                <button @click="adjustDevice(s, 1, true)" class="px-1 py-0.5 rounded text-[9px] bg-gray-100 dark:bg-gray-800 hover:bg-gray-200">+1</button>
                <button @click="adjustDevice(s, 5, true)" class="px-1 py-0.5 rounded text-[9px] bg-gray-100 dark:bg-gray-800 hover:bg-gray-200">+5</button>
                <button @click="adjustDevice(s, 10, true)" class="px-1 py-0.5 rounded text-[9px] bg-gray-100 dark:bg-gray-800 hover:bg-gray-200">+10</button>
              </div>
            </td>
            <td class="admin-td">
              <div class="flex flex-wrap gap-1">
                <button @click="impersonate(s)" class="px-2 py-1 rounded text-[10px] bg-blue-500 text-white hover:bg-blue-600">后台</button>
                <button @click="resetSub(s)" class="px-2 py-1 rounded text-[10px] bg-yellow-500 text-white hover:bg-yellow-600">重置</button>
                <button @click="sendEmail(s)" class="px-2 py-1 rounded text-[10px] bg-green-500 text-white hover:bg-green-600">发送</button>
              </div>
              <div class="flex flex-wrap gap-1 mt-1">
                <button @click="toggleUser(s)" class="px-2 py-1 rounded text-[10px]" :class="s.user_status==='active'?'bg-orange-500 text-white hover:bg-orange-600':'bg-green-500 text-white hover:bg-green-600'">{{ s.user_status==='active'?'禁用':'启用' }}</button>
                <button @click="deleteSub(s)" class="px-2 py-1 rounded text-[10px] bg-red-500 text-white hover:bg-red-600">删除</button>
                <button @click="clearDevices(s)" class="px-2 py-1 rounded text-[10px] bg-gray-500 text-white hover:bg-gray-600">清理</button>
              </div>
            </td>
          </tr>
          <tr v-if="!list.length"><td colspan="8" class="admin-td text-center text-gray-400 py-8">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div class="flex items-center justify-between text-sm text-gray-500">
      <span>共 {{ total }} 条</span>
      <div class="flex gap-2">
        <button @click="page > 1 && (page--, loadData())" :disabled="page <= 1" class="admin-btn-sm">上一页</button>
        <span class="px-2 py-1">{{ page }} / {{ totalPages }}</span>
        <button @click="page < totalPages && (page++, loadData())" :disabled="page >= totalPages" class="admin-btn-sm">下一页</button>
      </div>
    </div>

    <!-- QR Modal -->
    <div v-if="qrModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="qrModal=false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 text-center">
        <img :src="qrUrl(qrModalUrl)" class="w-64 h-64 mx-auto" />
        <p class="text-xs text-gray-400 mt-2 max-w-[260px] break-all">{{ qrModalUrl }}</p>
        <button @click="qrModal=false" class="admin-btn-secondary mt-3">关闭</button>
      </div>
    </div>

    <!-- Edit Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal=false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-md mx-4 border border-gray-200 dark:border-gray-800">
        <h3 class="font-bold mb-4">{{ editForm.id ? '编辑订阅 #' + editForm.id : '新建订阅' }}</h3>
        <div class="space-y-3">
          <div v-if="!editForm.id"><label class="admin-label">用户ID</label><input v-model.number="editForm.user_id" type="number" class="admin-input w-full" /></div>
          <div v-if="!editForm.id"><label class="admin-label">套餐ID</label><input v-model.number="editForm.plan_id" type="number" class="admin-input w-full" /></div>
          <div><label class="admin-label">设备限制 (0=不限)</label><input v-model.number="editForm.device_limit" type="number" class="admin-input w-full" /></div>
          <div><label class="admin-label">到期时间</label><input v-model="editForm.expired_at" type="date" class="admin-input w-full" /></div>
          <div><label class="admin-label">状态</label>
            <select v-model="editForm.status" class="admin-input w-full">
              <option value="active">有效</option><option value="expired">已过期</option><option value="cancelled">已取消</option>
            </select>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showModal=false" class="admin-btn-secondary">取消</button>
          <button @click="saveSub" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '../../api'

const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 15
const search = ref('')
const statusFilter = ref('')
const showModal = ref(false)
const saving = ref(false)
const editForm = ref({})
const qrModal = ref(false)
const qrModalUrl = ref('')

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

function qrUrl(url) {
  return `https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(url)}`
}
function showQR(s) { qrModalUrl.value = s.subscription_url; qrModal.value = true }
function copy(text) {
  navigator.clipboard.writeText(text).then(() => alert('已复制')).catch(() => {})
}

async function loadData() {
  try {
    const res = await adminAPI.getSubscriptions({ page: page.value, page_size: pageSize, search: search.value, status: statusFilter.value })
    list.value = res.data || []
    total.value = res.total || 0
  } catch (e) { console.error(e) }
}

async function extend(s, days) {
  try {
    const res = await adminAPI.extendSubscription(s.id, { days })
    s.expired_at = res.data?.expired_at || s.expired_at
    s.status = 'active'
  } catch (e) { alert('延期失败') }
}

async function adjustDevice(s, delta, absolute) {
  const newLimit = absolute ? (s.device_limit <= 0 ? 0 : s.device_limit) + delta : Math.max(0, (s.device_limit <= 0 ? 0 : s.device_limit) + delta)
  try {
    await adminAPI.setDeviceLimit(s.id, { device_limit: newLimit })
    s.device_limit = newLimit
  } catch (e) { alert('设置失败') }
}

async function impersonate(s) {
  try {
    const res = await adminAPI.impersonateUser(s.user_id)
    const token = res.data?.token
    if (token) {
      window.open(`/#/dashboard?impersonate=${token}`, '_blank')
    }
  } catch (e) { alert('操作失败') }
}

async function resetSub(s) {
  if (!confirm('确定重置订阅地址？旧地址将立即失效')) return
  try {
    await adminAPI.resetSubscription(s.id)
    loadData()
  } catch (e) { alert('重置失败') }
}

async function sendEmail(s) {
  try {
    await adminAPI.sendSubscriptionEmail(s.id)
    alert('邮件已加入发送队列')
  } catch (e) { alert('发送失败') }
}

async function toggleUser(s) {
  const action = s.user_status === 'active' ? '禁用' : '启用'
  if (!confirm(`确定${action}该用户？`)) return
  try {
    if (s.user_status === 'active') {
      await adminAPI.disableUser(s.user_id)
      s.user_status = 'disabled'
    } else {
      await adminAPI.enableUser(s.user_id)
      s.user_status = 'active'
    }
  } catch (e) { alert('操作失败') }
}

async function deleteSub(s) {
  if (!confirm(`确定删除订阅 #${s.id}？`)) return
  try { await adminAPI.deleteSubscription(s.id); loadData() } catch (e) { alert('删除失败') }
}

async function clearDevices(s) {
  if (!confirm('确定清除所有在线设备？')) return
  try {
    await adminAPI.clearDevices(s.id)
    s.current_devices = 0
  } catch (e) { alert('清除失败') }
}

function editSub(s) { editForm.value = { ...s, expired_at: s.expired_at?.slice(0, 10) }; showModal.value = true }
function createSub() { editForm.value = { user_id: '', plan_id: '', device_limit: 3, expired_at: '', status: 'active' }; showModal.value = true }

async function saveSub() {
  saving.value = true
  try {
    const p = { device_limit: editForm.value.device_limit || 0, expired_at: editForm.value.expired_at, status: editForm.value.status }
    if (editForm.value.id) { await adminAPI.updateSubscription(editForm.value.id, p) }
    else { await adminAPI.createSubscription({ ...p, user_id: editForm.value.user_id, plan_id: editForm.value.plan_id }) }
    showModal.value = false; loadData()
  } catch (e) { alert('保存失败') }
  saving.value = false
}

onMounted(loadData)
</script>
