<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">公告列表</h2>
      <button @click="openCreate" class="admin-btn">+ 新建公告</button>
    </div>

    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">ID</th>
            <th class="admin-th">标题</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">排序</th>
            <th class="admin-th">创建时间</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in items" :key="a.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td">{{ a.id }}</td>
            <td class="admin-td font-medium">{{ a.title }}</td>
            <td class="admin-td"><span :class="a.status === 'published' ? 'text-green-500' : 'text-gray-400'">{{ a.status === 'published' ? '已发布' : '草稿' }}</span></td>
            <td class="admin-td">{{ a.sort }}</td>
            <td class="admin-td text-xs text-gray-400">{{ a.created_at?.slice(0, 16) }}</td>
            <td class="admin-td">
              <button @click="editItem(a)" class="text-blue-500 text-xs mr-2">编辑</button>
              <button @click="deleteItem(a)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!items.length"><td colspan="6" class="admin-td text-center text-gray-400">暂无公告</td></tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-2xl mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ isEdit ? '编辑公告' : '新建公告' }}</h3>
        <div class="space-y-3">
          <div><label class="admin-label">标题</label><input v-model="form.title" class="admin-input w-full" /></div>
          <div><label class="admin-label">内容 (支持HTML)</label><textarea v-model="form.content" class="admin-input w-full font-mono text-xs" rows="10"></textarea></div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">排序</label><input v-model.number="form.sort" type="number" class="admin-input w-full" /></div>
            <div><label class="admin-label">状态</label>
              <select v-model="form.status" class="admin-input w-full">
                <option value="published">已发布</option>
                <option value="draft">草稿</option>
              </select>
            </div>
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
const defaultForm = { title: '', content: '', sort: 0, status: 'published' }
const form = ref({ ...defaultForm })

async function loadItems() {
  try { const res = await adminAPI.getAnnouncements(); items.value = res.data || [] } catch (e) { console.error(e) }
}

function openCreate() { form.value = { ...defaultForm }; isEdit.value = false; showModal.value = true }
function editItem(a) { form.value = { ...a }; isEdit.value = true; showModal.value = true }

async function saveItem() {
  saving.value = true
  try {
    if (isEdit.value) { await adminAPI.updateAnnouncement(form.value.id, form.value) }
    else { await adminAPI.createAnnouncement(form.value) }
    showModal.value = false; loadItems()
  } catch (e) { alert('保存失败') }
  saving.value = false
}

async function deleteItem(a) {
  if (!confirm(`确定删除公告 "${a.title}"？`)) return
  try { await adminAPI.deleteAnnouncement(a.id); loadItems() } catch (e) { alert('删除失败') }
}

onMounted(loadItems)
</script>
