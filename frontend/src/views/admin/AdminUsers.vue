<template>
  <div class="space-y-4">
    <!-- Search -->
    <div class="flex items-center gap-3">
      <input v-model="search" @keyup.enter="loadUsers" placeholder="搜索邮箱/用户名..." class="admin-input flex-1" />
      <button @click="loadUsers" class="admin-btn">搜索</button>
    </div>

    <!-- Table -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">ID</th>
            <th class="admin-th">邮箱</th>
            <th class="admin-th">用户名</th>
            <th class="admin-th">余额</th>
            <th class="admin-th">佣金</th>
            <th class="admin-th">管理员</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">注册时间</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td">{{ u.id }}</td>
            <td class="admin-td">{{ u.email }}</td>
            <td class="admin-td">{{ u.name || '-' }}</td>
            <td class="admin-td">¥{{ Number(u.balance).toFixed(2) }}</td>
            <td class="admin-td">¥{{ Number(u.commission_balance).toFixed(2) }}</td>
            <td class="admin-td"><span :class="u.is_admin ? 'text-primary font-bold' : 'text-gray-400'">{{ u.is_admin ? '是' : '否' }}</span></td>
            <td class="admin-td"><span :class="u.status === 'active' ? 'text-green-500' : 'text-red-500'">{{ u.status === 'active' ? '正常' : '禁用' }}</span></td>
            <td class="admin-td text-xs text-gray-400">{{ u.created_at?.slice(0, 10) }}</td>
            <td class="admin-td">
              <button @click="editUser(u)" class="text-blue-500 hover:text-blue-600 text-xs mr-2">编辑</button>
              <button @click="deleteUser(u)" class="text-red-500 hover:text-red-600 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!users.length"><td colspan="9" class="admin-td text-center text-gray-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div class="flex items-center justify-between text-sm text-gray-500">
      <span>共 {{ total }} 条</span>
      <div class="flex gap-2">
        <button @click="page > 1 && (page--, loadUsers())" :disabled="page <= 1" class="admin-btn-sm">上一页</button>
        <span class="px-2 py-1">{{ page }} / {{ totalPages }}</span>
        <button @click="page < totalPages && (page++, loadUsers())" :disabled="page >= totalPages" class="admin-btn-sm">下一页</button>
      </div>
    </div>

    <!-- Edit Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-md mx-4 border border-gray-200 dark:border-gray-800">
        <h3 class="font-bold mb-4">编辑用户 #{{ editForm.id }}</h3>
        <div class="space-y-3">
          <div><label class="admin-label">邮箱</label><input v-model="editForm.email" class="admin-input w-full" /></div>
          <div><label class="admin-label">用户名</label><input v-model="editForm.name" class="admin-input w-full" /></div>
          <div><label class="admin-label">新密码 (留空不修改)</label><input v-model="editForm.password" type="password" class="admin-input w-full" /></div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">余额</label><input v-model.number="editForm.balance" type="number" step="0.01" class="admin-input w-full" /></div>
            <div><label class="admin-label">佣金比例</label><input v-model.number="editForm.commission_rate" type="number" step="0.01" class="admin-input w-full" /></div>
          </div>
          <div class="flex gap-4">
            <label class="flex items-center gap-2"><input type="checkbox" v-model="editForm.is_admin" class="rounded" /><span class="text-sm">管理员</span></label>
            <label class="flex items-center gap-2">
              <select v-model="editForm.status" class="admin-input">
                <option value="active">正常</option>
                <option value="disabled">禁用</option>
              </select>
            </label>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showModal = false" class="admin-btn-secondary">取消</button>
          <button @click="saveUser" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const users = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 15
const search = ref('')
const showModal = ref(false)
const saving = ref(false)
const editForm = ref({})

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

async function loadUsers() {
  try {
    const res = await adminAPI.getUsers({ page: page.value, page_size: pageSize, search: search.value })
    users.value = res.data || []
    total.value = res.total || 0
  } catch (e) { console.error(e) }
}

function editUser(u) {
  editForm.value = { ...u, password: '', commission_rate: u.commission_rate || 0.1 }
  showModal.value = true
}

async function saveUser() {
  saving.value = true
  try {
    await adminAPI.updateUser(editForm.value.id, editForm.value)
    showModal.value = false
    loadUsers()
  } catch (e) { alert('保存失败') }
  saving.value = false
}

async function deleteUser(u) {
  if (!confirm(`确定删除用户 ${u.email}？此操作不可恢复！`)) return
  try {
    await adminAPI.deleteUser(u.id)
    loadUsers()
  } catch (e) { alert('删除失败') }
}

onMounted(loadUsers)
</script>
