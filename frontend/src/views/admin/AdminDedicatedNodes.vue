<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">专线节点管理</h2>
      <div class="flex gap-2">
        <button @click="showAssignModal = true" class="admin-btn bg-purple-600 hover:bg-purple-700" v-if="selectedIds.length">👥 批量分配用户</button>
        <button @click="showImportModal = true" class="admin-btn bg-green-600 hover:bg-green-700">📥 导入</button>
        <button @click="openCreate" class="admin-btn">+ 新建</button>
      </div>
    </div>

    <!-- 搜索筛选 -->
    <div class="flex flex-wrap gap-2 items-center">
      <input v-model="search" placeholder="搜索名称/链接..." class="admin-input text-sm py-1 w-48" />
      <select v-model="filterStatus" class="admin-input text-sm py-1">
        <option value="">全部状态</option>
        <option value="active">启用</option>
        <option value="inactive">停用</option>
      </select>
      <span class="text-xs text-gray-400 ml-auto">
        <span v-if="selectedIds.length" class="text-primary font-medium mr-2">已选 {{ selectedIds.length }}</span>
        共 {{ total }} 个专线节点
      </span>
    </div>

    <!-- 批量操作 -->
    <div v-if="selectedIds.length" class="flex items-center gap-2 p-2 rounded-lg bg-primary/5 border border-primary/20">
      <span class="text-sm text-primary font-medium">批量操作:</span>
      <button @click="showAssignModal = true" class="px-3 py-1 text-xs rounded-lg bg-purple-500 text-white">分配用户</button>
      <button @click="batchDelete" class="px-3 py-1 text-xs rounded-lg bg-red-500 text-white">删除</button>
      <button @click="selectedIds = []" class="px-3 py-1 text-xs rounded-lg border border-gray-300 dark:border-gray-600">取消</button>
    </div>

    <!-- 节点列表 -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th w-8"><input type="checkbox" :checked="allSelected" @change="toggleAll" /></th>
            <th class="admin-th">ID</th>
            <th class="admin-th">名称</th>
            <th class="admin-th">协议</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">已分配用户</th>
            <th class="admin-th">到期时间</th>
            <th class="admin-th">创建时间</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="n in items" :key="n.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td"><input type="checkbox" :value="n.id" v-model="selectedIds" /></td>
            <td class="admin-td">{{ n.id }}</td>
            <td class="admin-td font-medium">{{ n.display_name || n.name }}</td>
            <td class="admin-td"><span class="px-1.5 py-0.5 rounded text-xs bg-blue-100 dark:bg-blue-900/30 text-blue-600">{{ n.protocol }}</span></td>
            <td class="admin-td">
              <span :class="n.status === 'active' ? 'text-green-500' : 'text-red-500'">{{ n.status === 'active' ? '启用' : '停用' }}</span>
            </td>
            <td class="admin-td">
              <button @click="viewUsers(n)" class="text-blue-500 hover:underline text-xs">{{ n.assigned_users || 0 }} 人</button>
            </td>
            <td class="admin-td text-xs">{{ n.follow_user_expire ? '跟随用户' : (n.expire_time || '-') }}</td>
            <td class="admin-td text-xs text-gray-400">{{ n.created_at?.slice(0, 10) }}</td>
            <td class="admin-td whitespace-nowrap">
              <button @click="viewUsers(n)" class="text-purple-500 text-xs mr-2">用户</button>
              <button @click="copyLink(n)" class="text-blue-500 text-xs mr-2">复制</button>
              <button @click="editItem(n)" class="text-green-500 text-xs mr-2">编辑</button>
              <button @click="deleteItem(n)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!items.length"><td colspan="9" class="admin-td text-center text-gray-400">暂无专线节点</td></tr>
        </tbody>
      </table>
    </div>

    <!-- 分页 -->
    <div v-if="total > pageSize" class="flex justify-center gap-2">
      <button @click="page > 1 && (page--, loadItems())" :disabled="page <= 1" class="admin-btn-secondary text-xs px-3 py-1">上一页</button>
      <span class="text-sm text-gray-400 leading-8">{{ page }} / {{ Math.ceil(total / pageSize) }}</span>
      <button @click="page < Math.ceil(total / pageSize) && (page++, loadItems())" :disabled="page >= Math.ceil(total / pageSize)" class="admin-btn-secondary text-xs px-3 py-1">下一页</button>
    </div>

    <!-- 新建/编辑弹窗 -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ isEdit ? '编辑专线节点' : '新建专线节点' }}</h3>
        <div class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">节点名称</label><input v-model="form.name" class="admin-input w-full" placeholder="HK-IPLC-01" /></div>
            <div><label class="admin-label">显示名称</label><input v-model="form.display_name" class="admin-input w-full" placeholder="可选" /></div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">协议</label>
              <select v-model="form.protocol" class="admin-input w-full">
                <option value="vmess">VMess</option><option value="vless">VLESS</option>
                <option value="trojan">Trojan</option><option value="shadowsocks">Shadowsocks</option>
                <option value="hysteria2">Hysteria2</option>
              </select>
            </div>
            <div><label class="admin-label">状态</label>
              <select v-model="form.status" class="admin-input w-full">
                <option value="active">启用</option><option value="inactive">停用</option>
              </select>
            </div>
          </div>
          <div>
            <label class="admin-label">原始链接</label>
            <textarea v-model="form.raw_link" class="admin-input w-full h-20 font-mono text-xs" placeholder="vless://..."></textarea>
          </div>
          <div>
            <label class="admin-label">配置(JSON)</label>
            <textarea v-model="form.config" class="admin-input w-full h-16 font-mono text-xs" placeholder="可选"></textarea>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">到期时间</label><input v-model="form.expire_time" type="date" class="admin-input w-full" /></div>
            <div class="flex items-end pb-1">
              <label class="flex items-center gap-2 text-sm">
                <input type="checkbox" v-model="form.follow_user_expire" />
                跟随用户到期时间
              </label>
            </div>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showModal = false" class="admin-btn-secondary">取消</button>
          <button @click="saveItem" :disabled="saving" class="admin-btn">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>

    <!-- 导入弹窗 -->
    <div v-if="showImportModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showImportModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800">
        <h3 class="font-bold mb-4">导入专线节点</h3>
        <div class="space-y-3">
          <div>
            <label class="admin-label">节点链接（每行一个）</label>
            <textarea v-model="importLinks" class="admin-input w-full h-48 font-mono text-xs" placeholder="vless://uuid@server:443?type=tcp#名称&#10;trojan://pass@server:443#名称"></textarea>
            <div class="text-xs text-gray-400 mt-1">{{ importLinkCount }} 个链接</div>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showImportModal = false" class="admin-btn-secondary">取消</button>
          <button @click="doImport" :disabled="importing" class="admin-btn">{{ importing ? '导入中...' : '开始导入' }}</button>
        </div>
        <div v-if="importMsg" class="mt-2 p-2 rounded text-xs" :class="importMsgType === 'error' ? 'bg-red-50 text-red-600' : 'bg-green-50 text-green-600'">{{ importMsg }}</div>
      </div>
    </div>

    <!-- 用户分配弹窗 -->
    <div v-if="showUsersModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showUsersModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">已分配用户 — {{ currentNode?.display_name || currentNode?.name }}</h3>
        <div class="space-y-2 mb-4">
          <div v-for="u in nodeUsers" :key="u.id" class="flex items-center justify-between p-2 rounded-lg bg-gray-50 dark:bg-gray-800/50">
            <div>
              <span class="text-sm font-medium">{{ u.user_email }}</span>
              <span class="text-xs text-gray-400 ml-2">ID:{{ u.user_id }}</span>
            </div>
            <button @click="removeUser(u)" class="text-red-500 text-xs">移除</button>
          </div>
          <div v-if="!nodeUsers.length" class="text-center text-gray-400 text-sm py-4">暂无分配用户</div>
        </div>
        <div class="border-t border-gray-200 dark:border-gray-700 pt-3">
          <div class="text-sm font-medium mb-2">添加用户</div>
          <div class="flex gap-2">
            <input v-model="userSearch" @input="searchUsers" placeholder="搜索邮箱/名称..." class="admin-input text-sm flex-1" />
          </div>
          <div v-if="searchedUsers.length" class="mt-2 max-h-40 overflow-y-auto space-y-1">
            <div v-for="u in searchedUsers" :key="u.id" class="flex items-center justify-between p-2 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-800/50 cursor-pointer" @click="addUser(u)">
              <span class="text-sm">{{ u.email }} <span class="text-gray-400">({{ u.name || 'N/A' }})</span></span>
              <span class="text-xs text-primary">+ 添加</span>
            </div>
          </div>
        </div>
        <div class="flex justify-between mt-4">
          <button @click="clearAllUsers" class="text-red-500 text-xs" v-if="nodeUsers.length">清空所有用户</button>
          <button @click="showUsersModal = false" class="admin-btn-secondary ml-auto">关闭</button>
        </div>
      </div>
    </div>

    <!-- 批量分配弹窗 -->
    <div v-if="showAssignModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showAssignModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800">
        <h3 class="font-bold mb-4">批量分配用户（{{ selectedIds.length }} 个节点）</h3>
        <div class="space-y-3">
          <div>
            <label class="admin-label">搜索用户</label>
            <input v-model="batchUserSearch" @input="searchBatchUsers" placeholder="搜索邮箱/名称..." class="admin-input w-full" />
          </div>
          <div class="max-h-48 overflow-y-auto space-y-1">
            <div v-for="u in batchSearchedUsers" :key="u.id"
              class="flex items-center justify-between p-2 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-800/50 cursor-pointer"
              @click="toggleBatchUser(u)">
              <span class="text-sm">{{ u.email }}</span>
              <span v-if="batchSelectedUserIds.includes(u.id)" class="text-xs text-green-500">✓ 已选</span>
              <span v-else class="text-xs text-gray-400">选择</span>
            </div>
          </div>
          <div v-if="batchSelectedUserIds.length" class="text-xs text-primary">已选 {{ batchSelectedUserIds.length }} 个用户</div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showAssignModal = false" class="admin-btn-secondary">取消</button>
          <button @click="doBatchAssign" :disabled="!batchSelectedUserIds.length" class="admin-btn">确认分配</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const items = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const search = ref('')
const filterStatus = ref('')
const selectedIds = ref([])

// Modals
const showModal = ref(false)
const showImportModal = ref(false)
const showUsersModal = ref(false)
const showAssignModal = ref(false)
const isEdit = ref(false)
const saving = ref(false)

const defaultForm = { name: '', display_name: '', protocol: 'vmess', config: '', raw_link: '', status: 'active', expire_time: '', follow_user_expire: false }
const form = ref({ ...defaultForm })

// Import
const importLinks = ref('')
const importing = ref(false)
const importMsg = ref('')
const importMsgType = ref('success')
const importLinkCount = computed(() => importLinks.value.split('\n').map(s => s.trim()).filter(Boolean).length)

// Users modal
const currentNode = ref(null)
const nodeUsers = ref([])
const userSearch = ref('')
const searchedUsers = ref([])

// Batch assign
const batchUserSearch = ref('')
const batchSearchedUsers = ref([])
const batchSelectedUserIds = ref([])

const allSelected = computed(() => items.value.length > 0 && items.value.every(n => selectedIds.value.includes(n.id)))

function toggleAll() {
  if (allSelected.value) selectedIds.value = []
  else selectedIds.value = items.value.map(n => n.id)
}

async function loadItems() {
  try {
    const res = await adminAPI.getCustomNodes({ keyword: search.value, status: filterStatus.value, page: page.value, page_size: pageSize.value })
    items.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) { console.error(e) }
}

function openCreate() { form.value = { ...defaultForm }; isEdit.value = false; showModal.value = true }
function editItem(n) { form.value = { ...n }; isEdit.value = true; showModal.value = true }

async function saveItem() {
  saving.value = true
  try {
    if (isEdit.value) { await adminAPI.updateCustomNode(form.value.id, form.value) }
    else { await adminAPI.createCustomNode(form.value) }
    showModal.value = false; loadItems()
  } catch (e) { alert('保存失败: ' + (e.response?.data?.message || e.message)) }
  saving.value = false
}

async function deleteItem(n) {
  if (!confirm(`确定删除 "${n.display_name || n.name}"？`)) return
  try { await adminAPI.deleteCustomNode(n.id); loadItems() } catch (e) { alert('删除失败') }
}

async function batchDelete() {
  if (!confirm(`确定删除 ${selectedIds.value.length} 个专线节点？`)) return
  try {
    await adminAPI.batchDeleteCustomNodes({ ids: selectedIds.value })
    selectedIds.value = []; loadItems()
  } catch (e) { alert('批量删除失败') }
}

function copyLink(n) {
  const link = n.raw_link || `${n.protocol}://${n.name}`
  navigator.clipboard.writeText(link).then(() => alert('已复制')).catch(() => alert('复制失败'))
}

// Import
async function doImport() {
  const text = importLinks.value.trim()
  if (!text) { importMsg.value = '请输入节点链接'; importMsgType.value = 'error'; return }
  importing.value = true; importMsg.value = ''
  try {
    const res = await adminAPI.importCustomNodes({ links: text })
    importMsg.value = res.message || '导入完成'
    importMsgType.value = 'success'
    importLinks.value = ''; loadItems()
  } catch (e) {
    importMsg.value = '导入失败: ' + (e.response?.data?.message || e.message)
    importMsgType.value = 'error'
  }
  importing.value = false
}

// User management
async function viewUsers(n) {
  currentNode.value = n
  showUsersModal.value = true
  try {
    const res = await adminAPI.getCustomNodeUsers(n.id)
    nodeUsers.value = res.data || []
  } catch (e) { nodeUsers.value = [] }
}

let searchTimer = null
function searchUsers() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(async () => {
    if (!userSearch.value) { searchedUsers.value = []; return }
    try {
      const res = await adminAPI.getUsersSimple({ keyword: userSearch.value })
      searchedUsers.value = (res.data || []).filter(u => !nodeUsers.value.some(nu => nu.user_id === u.id))
    } catch (e) { searchedUsers.value = [] }
  }, 300)
}

async function addUser(u) {
  try {
    await adminAPI.assignCustomNodeUsers(currentNode.value.id, { user_ids: [u.id] })
    searchedUsers.value = searchedUsers.value.filter(su => su.id !== u.id)
    const res = await adminAPI.getCustomNodeUsers(currentNode.value.id)
    nodeUsers.value = res.data || []
    loadItems()
  } catch (e) { alert('分配失败') }
}

async function removeUser(u) {
  if (!confirm(`移除用户 ${u.user_email}？`)) return
  try {
    await adminAPI.removeCustomNodeUser(currentNode.value.id, u.user_id)
    nodeUsers.value = nodeUsers.value.filter(nu => nu.id !== u.id)
    loadItems()
  } catch (e) { alert('移除失败') }
}

async function clearAllUsers() {
  if (!confirm('确定清空所有已分配用户？')) return
  try {
    await adminAPI.removeCustomNodeAllUsers(currentNode.value.id)
    nodeUsers.value = []; loadItems()
  } catch (e) { alert('清空失败') }
}

// Batch assign
let batchTimer = null
function searchBatchUsers() {
  clearTimeout(batchTimer)
  batchTimer = setTimeout(async () => {
    if (!batchUserSearch.value) { batchSearchedUsers.value = []; return }
    try {
      const res = await adminAPI.getUsersSimple({ keyword: batchUserSearch.value })
      batchSearchedUsers.value = res.data || []
    } catch (e) { batchSearchedUsers.value = [] }
  }, 300)
}

function toggleBatchUser(u) {
  const idx = batchSelectedUserIds.value.indexOf(u.id)
  if (idx >= 0) batchSelectedUserIds.value.splice(idx, 1)
  else batchSelectedUserIds.value.push(u.id)
}

async function doBatchAssign() {
  try {
    await adminAPI.batchAssignCustomNodes({ node_ids: selectedIds.value, user_ids: batchSelectedUserIds.value })
    alert('批量分配成功')
    showAssignModal.value = false
    batchSelectedUserIds.value = []; batchUserSearch.value = ''; batchSearchedUsers.value = []
    loadItems()
  } catch (e) { alert('批量分配失败') }
}

// Watch search/filter
let loadTimer = null
function debounceLoad() {
  clearTimeout(loadTimer)
  loadTimer = setTimeout(() => { page.value = 1; loadItems() }, 300)
}

import { watch } from 'vue'
watch([search, filterStatus], debounceLoad)

onMounted(loadItems)
</script>
