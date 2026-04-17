<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">知识库管理</h2>
      <div class="flex gap-2">
        <button @click="openCategoryModal" class="admin-btn bg-gray-600 hover:bg-gray-700">+ 新建分类</button>
        <button @click="openArticleModal" class="admin-btn">+ 新建文章</button>
      </div>
    </div>

    <!-- 分类管理 -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4">
      <div class="text-xs font-medium text-gray-400 uppercase tracking-wide mb-3">分类列表</div>
      <div class="flex flex-wrap gap-2">
        <span v-for="cat in categories" :key="cat.id"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm border cursor-pointer"
          :class="filterCat === cat.id ? 'bg-primary/10 border-primary text-primary' : 'bg-gray-50 dark:bg-gray-800 border-gray-200 dark:border-gray-700'"
          @click="filterCat = filterCat === cat.id ? 0 : cat.id">
          {{ cat.name }}
          <span class="text-xs text-gray-400">({{ cat.article_count || 0 }})</span>
          <button @click.stop="editCategory(cat)" class="text-blue-400 hover:text-blue-600 text-xs ml-1">✏️</button>
          <button @click.stop="deleteCategory(cat)" class="text-red-400 hover:text-red-600 text-xs">🗑</button>
        </span>
        <span v-if="!categories.length" class="text-sm text-gray-400">暂无分类</span>
      </div>
    </div>

    <!-- 文章列表 -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">ID</th>
            <th class="admin-th">标题</th>
            <th class="admin-th">分类</th>
            <th class="admin-th">排序</th>
            <th class="admin-th">浏览</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">更新时间</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in filteredArticles" :key="a.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td">{{ a.id }}</td>
            <td class="admin-td font-medium">{{ a.title }}</td>
            <td class="admin-td">{{ getCatName(a.category_id) }}</td>
            <td class="admin-td">{{ a.sort }}</td>
            <td class="admin-td">{{ a.view_count }}</td>
            <td class="admin-td">
              <span :class="a.status === 'published' ? 'text-green-500' : 'text-gray-400'">{{ a.status === 'published' ? '已发布' : '草稿' }}</span>
            </td>
            <td class="admin-td text-xs">{{ formatTime(a.updated_at) }}</td>
            <td class="admin-td whitespace-nowrap">
              <button @click="editArticle(a)" class="text-blue-500 text-xs mr-2">编辑</button>
              <button @click="deleteArticle(a)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!filteredArticles.length"><td colspan="8" class="admin-td text-center text-gray-400">暂无文章</td></tr>
        </tbody>
      </table>
    </div>

    <!-- 分类弹窗 -->
    <div v-if="showCatModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showCatModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-md mx-4 border border-gray-200 dark:border-gray-800">
        <h3 class="font-bold mb-4">{{ catForm.id ? '编辑分类' : '新建分类' }}</h3>
        <div class="space-y-3">
          <div><label class="admin-label">分类名称</label><input v-model="catForm.name" class="admin-input w-full" /></div>
          <div><label class="admin-label">排序（越小越前）</label><input v-model.number="catForm.sort" type="number" class="admin-input w-full" /></div>
          <div><label class="admin-label">描述</label><input v-model="catForm.description" class="admin-input w-full" /></div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showCatModal = false" class="px-4 py-2 text-sm rounded-lg border border-gray-200 dark:border-gray-700">取消</button>
          <button @click="saveCat" :disabled="saving" class="admin-btn">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>

    <!-- 文章弹窗 -->
    <div v-if="showArticleModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showArticleModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-3xl mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ articleForm.id ? '编辑文章' : '新建文章' }}</h3>
        <div class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">标题</label><input v-model="articleForm.title" class="admin-input w-full" /></div>
            <div><label class="admin-label">分类</label>
              <select v-model="articleForm.category_id" class="admin-input w-full">
                <option :value="0">未分类</option>
                <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
              </select>
            </div>
          </div>
          <div><label class="admin-label">内容（支持 HTML）</label>
            <textarea v-model="articleForm.content" class="admin-input w-full h-64 font-mono text-xs"></textarea>
          </div>
          <div class="grid grid-cols-3 gap-3">
            <div><label class="admin-label">排序</label><input v-model.number="articleForm.sort" type="number" class="admin-input w-full" /></div>
            <div><label class="admin-label">状态</label>
              <select v-model="articleForm.status" class="admin-input w-full">
                <option value="published">已发布</option>
                <option value="draft">草稿</option>
              </select>
            </div>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showArticleModal = false" class="px-4 py-2 text-sm rounded-lg border border-gray-200 dark:border-gray-700">取消</button>
          <button @click="saveArticle" :disabled="saving" class="admin-btn">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const categories = ref([])
const articles = ref([])
const filterCat = ref(0)
const saving = ref(false)
const showCatModal = ref(false)
const showArticleModal = ref(false)

const defaultCat = { name: '', description: '', sort: 0 }
const defaultArticle = { title: '', content: '', category_id: 0, summary: '', sort: 0, status: 'published' }
const catForm = ref({ ...defaultCat })
const articleForm = ref({ ...defaultArticle })

const filteredArticles = computed(() => {
  if (!filterCat.value) return articles.value
  return articles.value.filter(a => a.category_id === filterCat.value)
})

function getCatName(id) {
  const c = categories.value.find(c => c.id === id)
  return c ? c.name : '未分类'
}

function formatTime(t) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function openCategoryModal() { catForm.value = { ...defaultCat }; showCatModal.value = true }
function editCategory(c) { catForm.value = { ...c }; showCatModal.value = true }
function openArticleModal() { articleForm.value = { ...defaultArticle }; showArticleModal.value = true }
function editArticle(a) { articleForm.value = { ...a }; showArticleModal.value = true }

async function loadData() {
  try {
    const [catRes, artRes] = await Promise.all([
      adminAPI.getKnowledgeCategories(),
      adminAPI.getKnowledgeArticles()
    ])
    categories.value = catRes.data || catRes || []
    articles.value = artRes.data || artRes || []
  } catch (e) { console.error(e) }
}

async function saveCat() {
  saving.value = true
  try {
    if (catForm.value.id) await adminAPI.updateKnowledgeCategory(catForm.value.id, catForm.value)
    else await adminAPI.createKnowledgeCategory(catForm.value)
    showCatModal.value = false; loadData()
  } catch (e) { alert('保存失败: ' + (e.response?.data?.error || e.message)) }
  saving.value = false
}

async function deleteCategory(c) {
  if (!confirm(`确定删除分类 "${c.name}"？`)) return
  try { await adminAPI.deleteKnowledgeCategory(c.id); loadData() } catch (e) { alert('删除失败') }
}

async function saveArticle() {
  saving.value = true
  try {
    if (articleForm.value.id) await adminAPI.updateKnowledgeArticle(articleForm.value.id, articleForm.value)
    else await adminAPI.createKnowledgeArticle(articleForm.value)
    showArticleModal.value = false; loadData()
  } catch (e) { alert('保存失败: ' + (e.response?.data?.error || e.message)) }
  saving.value = false
}

async function deleteArticle(a) {
  if (!confirm(`确定删除文章 "${a.title}"？`)) return
  try { await adminAPI.deleteKnowledgeArticle(a.id); loadData() } catch (e) { alert('删除失败') }
}

onMounted(loadData)
</script>
