<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">优惠券管理</h2>
      <button @click="openCreate" class="admin-btn">+ 新建优惠券</button>
    </div>

    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">ID</th>
            <th class="admin-th">券码</th>
            <th class="admin-th">名称</th>
            <th class="admin-th">类型</th>
            <th class="admin-th">值</th>
            <th class="admin-th">使用限制</th>
            <th class="admin-th">已用</th>
            <th class="admin-th">有效期</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in items" :key="c.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td">{{ c.id }}</td>
            <td class="admin-td font-mono text-xs">{{ c.code }}</td>
            <td class="admin-td">{{ c.name }}</td>
            <td class="admin-td">{{ c.type === 'percent' ? '折扣' : '固定金额' }}</td>
            <td class="admin-td text-primary">{{ c.type === 'percent' ? c.value + '%' : '¥' + c.value }}</td>
            <td class="admin-td">{{ c.limit_use === -1 ? '不限' : c.limit_use }}</td>
            <td class="admin-td">{{ c.used_count }}</td>
            <td class="admin-td text-xs">{{ c.started_at || '-' }} ~ {{ c.expired_at || '-' }}</td>
            <td class="admin-td"><span :class="c.status === 'active' ? 'text-green-500' : 'text-red-500'">{{ c.status === 'active' ? '启用' : '禁用' }}</span></td>
            <td class="admin-td">
              <button @click="editItem(c)" class="text-blue-500 text-xs mr-2">编辑</button>
              <button @click="deleteItem(c)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!items.length"><td colspan="10" class="admin-td text-center text-gray-400">暂无优惠券</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ isEdit ? '编辑优惠券' : '新建优惠券' }}</h3>
        <div class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">券码</label><input v-model="form.code" class="admin-input w-full" placeholder="留空自动生成" /></div>
            <div><label class="admin-label">名称</label><input v-model="form.name" class="admin-input w-full" /></div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">类型</label>
              <select v-model="form.type" class="admin-input w-full">
                <option value="percent">折扣(%)</option>
                <option value="fixed">固定金额(¥)</option>
              </select>
            </div>
            <div><label class="admin-label">值</label><input v-model.number="form.value" type="number" step="0.01" class="admin-input w-full" /></div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">使用限制(-1=不限)</label><input v-model.number="form.limit_use" type="number" class="admin-input w-full" /></div>
            <div><label class="admin-label">限定套餐ID(逗号分隔)</label><input v-model="form.limit_plan_ids" class="admin-input w-full" placeholder="留空=全部" /></div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">开始时间</label><input v-model="form.started_at" type="datetime-local" class="admin-input w-full" /></div>
            <div><label class="admin-label">结束时间</label><input v-model="form.expired_at" type="datetime-local" class="admin-input w-full" /></div>
          </div>
          <div><label class="admin-label">状态</label>
            <select v-model="form.status" class="admin-input w-full">
              <option value="active">启用</option>
              <option value="inactive">禁用</option>
            </select>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showModal = false" class="admin-btn-secondary">取消</button>
          <button @click="saveItem" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminAPI } from '@/api'

const items = ref([])
const showModal = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const defaultForm = { code: '', name: '', type: 'percent', value: 10, limit_use: -1, limit_plan_ids: '', started_at: '', expired_at: '', status: 'active' }
const form = ref({ ...defaultForm })

async function loadItems() {
  try { const res = await adminAPI.getCoupons(); items.value = res.data || [] } catch (e) { console.error(e) }
}
function openCreate() { form.value = { ...defaultForm }; isEdit.value = false; showModal.value = true }
function editItem(c) { form.value = { ...c }; isEdit.value = true; showModal.value = true }
async function saveItem() {
  saving.value = true
  try {
    if (isEdit.value) { await adminAPI.updateCoupon(form.value.id, form.value) }
    else { await adminAPI.createCoupon(form.value) }
    showModal.value = false; loadItems()
  } catch (e) { alert('保存失败') }
  saving.value = false
}
async function deleteItem(c) {
  if (!confirm(`确定删除优惠券 "${c.code}"？`)) return
  try { await adminAPI.deleteCoupon(c.id); loadItems() } catch (e) { alert('删除失败') }
}
onMounted(loadItems)
</script>
