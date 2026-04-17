<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">套餐列表</h2>
      <button @click="openCreate" class="admin-btn">+ 新建套餐</button>
    </div>

    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">ID</th>
            <th class="admin-th">名称</th>
            <th class="admin-th">价格</th>
            <th class="admin-th">周期</th>
            <th class="admin-th">设备数</th>
            <th class="admin-th">排序</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in plans" :key="p.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td">{{ p.id }}</td>
            <td class="admin-td font-medium">{{ p.name }}</td>
            <td class="admin-td text-primary">¥{{ Number(p.price).toFixed(2) }}</td>
            <td class="admin-td">{{ p.cycle }}</td>
            <td class="admin-td">{{ p.device_limit < 0 ? '不限' : (p.device_limit || '不限') }}</td>
            <td class="admin-td">{{ p.sort }}</td>
            <td class="admin-td"><span :class="p.status === 'active' ? 'text-green-500' : 'text-red-500'">{{ p.status === 'active' ? '上架' : '下架' }}</span></td>
            <td class="admin-td">
              <button @click="editPlan(p)" class="text-blue-500 text-xs mr-2">编辑</button>
              <button @click="deletePlan(p)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!plans.length"><td colspan="8" class="admin-td text-center text-gray-400">暂无套餐</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ isEdit ? '编辑套餐' : '新建套餐' }}</h3>
        <div class="space-y-3">
          <div><label class="admin-label">名称</label><input v-model="form.name" class="admin-input w-full" /></div>
          <div><label class="admin-label">描述</label><textarea v-model="form.description" class="admin-input w-full" rows="2"></textarea></div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">价格 (元)</label><input v-model.number="form.price" type="number" step="0.01" class="admin-input w-full" /></div>
            <div><label class="admin-label">周期</label>
              <select v-model="form.cycle" class="admin-input w-full">
                <option value="monthly">月付</option>
                <option value="quarterly">季付</option>
                <option value="yearly">年付</option>
              </select>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">设备数限制</label><input v-model.number="form.device_limit" type="number" class="admin-input w-full" placeholder="0=不限" /></div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">排序</label><input v-model.number="form.sort" type="number" class="admin-input w-full" /></div>
            <div><label class="admin-label">状态</label>
              <select v-model="form.status" class="admin-input w-full">
                <option value="active">上架</option>
                <option value="inactive">下架</option>
              </select>
            </div>
          </div>
          <div><label class="admin-label">特性 (JSON数组)</label><input v-model="form.features" class="admin-input w-full" placeholder='["特性1","特性2"]' /></div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showModal = false" class="admin-btn-secondary">取消</button>
          <button @click="savePlan" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminAPI } from '@/api'

const plans = ref([])
const showModal = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const defaultForm = { name: '', description: '', price: 0, cycle: 'monthly', device_limit: 3, sort: 0, status: 'active', features: '[]' }
const form = ref({ ...defaultForm })

async function loadPlans() {
  try {
    const res = await adminAPI.getPlans()
    plans.value = res.data || []
  } catch (e) { console.error(e) }
}

function openCreate() {
  form.value = { ...defaultForm }
  isEdit.value = false
  showModal.value = true
}

function editPlan(p) {
  const f = { ...p, features: typeof p.features === 'string' ? p.features : JSON.stringify(p.features || []) }
  form.value = f
  isEdit.value = true
  showModal.value = true
}

async function savePlan() {
  saving.value = true
  try {
    const data = { ...form.value }
    if (typeof data.features === 'string') {
      try { data.features = JSON.parse(data.features) } catch { data.features = [] }
    }
    if (isEdit.value) {
      await adminAPI.updatePlan(form.value.id, data)
    } else {
      await adminAPI.createPlan(data)
    }
    showModal.value = false
    loadPlans()
  } catch (e) { alert('保存失败') }
  saving.value = false
}

async function deletePlan(p) {
  if (!confirm(`确定删除套餐 "${p.name}"？`)) return
  try { await adminAPI.deletePlan(p.id); loadPlans() } catch (e) { alert('删除失败') }
}

onMounted(loadPlans)
</script>
