<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">节点管理</h2>
      <div class="flex gap-2">
        <button @click="showImportModal = true" class="admin-btn bg-green-600 hover:bg-green-700">📥 批量导入</button>
        <button @click="openCreate" class="admin-btn">+ 新建节点</button>
      </div>
    </div>

    <!-- 搜索和筛选 -->
    <div class="flex flex-wrap gap-2 items-center">
      <input v-model="search" placeholder="搜索名称/地址/国家..." class="admin-input text-sm py-1 w-48" />
      <select v-model="filterGroup" class="admin-input text-sm py-1">
        <option value="">全部分组</option>
        <option v-for="g in groups" :key="g" :value="g">{{ g }}</option>
      </select>
      <select v-model="filterLineType" class="admin-input text-sm py-1">
        <option value="">全部线路</option>
        <option value="normal">普通</option>
        <option value="dedicated">专线</option>
        <option value="iplc">IPLC</option>
        <option value="iepl">IEPL</option>
        <option value="relay">中转</option>
      </select>
      <select v-model="filterStatus" class="admin-input text-sm py-1">
        <option value="">全部状态</option>
        <option value="online">在线</option>
        <option value="offline">离线</option>
      </select>
      <select v-model="filterCountry" class="admin-input text-sm py-1">
        <option value="">全部国家</option>
        <option v-for="c in countries" :key="c" :value="c">{{ c }}</option>
      </select>
      <span class="text-xs text-gray-400 ml-auto">
        <span v-if="selectedIds.length" class="text-primary font-medium mr-2">已选 {{ selectedIds.length }}</span>
        共 {{ filtered.length }} 个节点
      </span>
    </div>

    <!-- 批量操作栏 -->
    <div v-if="selectedIds.length" class="flex items-center gap-2 p-2 rounded-lg bg-primary/5 border border-primary/20">
      <span class="text-sm text-primary font-medium">批量操作:</span>
<!-- PLACEHOLDER_BATCH_BUTTONS -->
      <button @click="batchAction('online')" class="px-3 py-1 text-xs rounded-lg bg-green-500 text-white">上线</button>
      <button @click="batchAction('offline')" class="px-3 py-1 text-xs rounded-lg bg-yellow-500 text-white">下线</button>
      <button @click="batchAction('delete')" class="px-3 py-1 text-xs rounded-lg bg-red-500 text-white">删除</button>
      <button @click="selectedIds = []" class="px-3 py-1 text-xs rounded-lg border border-gray-300 dark:border-gray-600">取消选择</button>
    </div>

    <!-- 节点列表 -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th w-8"><input type="checkbox" :checked="allSelected" @change="toggleAll" /></th>
            <th class="admin-th">ID</th>
            <th class="admin-th">名称</th>
            <th class="admin-th">线路</th>
            <th class="admin-th">分组</th>
            <th class="admin-th">地区</th>
            <th class="admin-th">协议</th>
            <th class="admin-th">地址:端口</th>
            <th class="admin-th">排序</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in filtered" :key="s.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td"><input type="checkbox" :value="s.id" v-model="selectedIds" /></td>
            <td class="admin-td">{{ s.id }}</td>
            <td class="admin-td font-medium">{{ s.name }}</td>
            <td class="admin-td"><span :class="lineClass(s.line_type)" class="px-1.5 py-0.5 rounded text-xs">{{ lineLabel(s.line_type) }}</span></td>
            <td class="admin-td">{{ s.group || '-' }}</td>
            <td class="admin-td">{{ [s.country, s.city].filter(Boolean).join(' ') || '-' }}</td>
            <td class="admin-td"><span class="px-1.5 py-0.5 rounded text-xs bg-blue-100 dark:bg-blue-900/30 text-blue-600">{{ s.protocol }}</span></td>
            <td class="admin-td text-xs font-mono">{{ s.host }}:{{ s.port }}</td>
            <td class="admin-td">{{ s.sort }}</td>
            <td class="admin-td"><span :class="s.status === 'online' ? 'text-green-500' : 'text-red-500'">{{ s.status === 'online' ? '在线' : '离线' }}</span></td>
            <td class="admin-td whitespace-nowrap">
              <button @click="editItem(s)" class="text-blue-500 text-xs mr-2">编辑</button>
              <button @click="copyItem(s)" class="text-purple-500 text-xs mr-2">复制</button>
              <button @click="deleteItem(s)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!filtered.length"><td colspan="11" class="admin-td text-center text-gray-400">暂无节点</td></tr>
        </tbody>
      </table>
    </div>

    <!-- 编辑/新建弹窗 -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-2xl mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ isEdit ? '编辑节点' : '新建节点' }}</h3>
        <div class="space-y-3">
          <div class="text-xs font-medium text-gray-400 uppercase tracking-wide">基本信息</div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">节点名称</label><input v-model="form.name" class="admin-input w-full" placeholder="🇭🇰 香港 01" /></div>
            <div><label class="admin-label">分组</label><input v-model="form.group" class="admin-input w-full" placeholder="Premium" list="groupList" />
              <datalist id="groupList"><option v-for="g in groups" :key="g" :value="g" /></datalist>
            </div>
          </div>
          <div class="grid grid-cols-3 gap-3">
            <div><label class="admin-label">国家/地区</label><input v-model="form.country" class="admin-input w-full" placeholder="HK" /></div>
            <div><label class="admin-label">城市</label><input v-model="form.city" class="admin-input w-full" /></div>
            <div><label class="admin-label">线路类型</label>
              <select v-model="form.line_type" class="admin-input w-full">
                <option value="normal">普通</option><option value="dedicated">专线</option>
                <option value="iplc">IPLC</option><option value="iepl">IEPL</option><option value="relay">中转</option>
              </select>
            </div>
          </div>
          <div class="text-xs font-medium text-gray-400 uppercase tracking-wide pt-2">连接配置</div>
          <div class="grid grid-cols-3 gap-3">
            <div><label class="admin-label">地址</label><input v-model="form.host" class="admin-input w-full" /></div>
            <div><label class="admin-label">端口</label><input v-model.number="form.port" type="number" class="admin-input w-full" /></div>
            <div><label class="admin-label">协议</label>
              <select v-model="form.protocol" class="admin-input w-full">
                <option value="vless">VLESS</option><option value="vmess">VMess</option>
                <option value="trojan">Trojan</option><option value="ss">Shadowsocks</option>
                <option value="ssr">ShadowsocksR</option><option value="hysteria2">Hysteria2</option>
                <option value="hysteria">Hysteria</option><option value="tuic">TUIC</option>
              </select>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">密钥/UUID/密码</label><input v-model="form.method" class="admin-input w-full" /></div>
            <div><label class="admin-label">标签(逗号分隔)</label><input v-model="form.tags" class="admin-input w-full" /></div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">混淆</label><input v-model="form.obfs" class="admin-input w-full" /></div>
            <div><label class="admin-label">混淆参数(JSON)</label><input v-model="form.obfs_param" class="admin-input w-full" /></div>
          </div>
          <div>
            <label class="admin-label">完整配置 / 原始链接</label>
            <textarea v-model="form.config" class="admin-input w-full" rows="3" placeholder="可选：粘贴完整节点链接或JSON配置"></textarea>
          </div>
          <div class="text-xs font-medium text-gray-400 uppercase tracking-wide pt-2">其他设置</div>
          <div class="grid grid-cols-3 gap-3">
            <div><label class="admin-label">排序</label><input v-model.number="form.sort" type="number" class="admin-input w-full" /></div>
            <div><label class="admin-label">状态</label>
              <select v-model="form.status" class="admin-input w-full">
                <option value="online">在线</option><option value="offline">离线</option>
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

    <!-- 批量导入弹窗 -->
<!-- PLACEHOLDER_IMPORT_MODAL -->
    <div v-if="showImportModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showImportModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-2xl mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">批量导入节点</h3>
        <div class="space-y-3">
          <div class="flex gap-2 mb-2">
            <button @click="importMode = 'links'" :class="['px-3 py-1.5 rounded-lg text-sm', importMode === 'links' ? 'bg-primary text-white' : 'bg-gray-100 dark:bg-gray-800']">节点链接</button>
            <button @click="importMode = 'subscription'" :class="['px-3 py-1.5 rounded-lg text-sm', importMode === 'subscription' ? 'bg-primary text-white' : 'bg-gray-100 dark:bg-gray-800']">订阅链接</button>
          </div>
          <div v-if="importMode === 'links'">
            <label class="admin-label">节点链接（每行一个，支持 vmess/vless/trojan/ss/hysteria2 等）</label>
            <textarea v-model="importLinks" class="admin-input w-full h-48 font-mono text-xs" placeholder="vless://uuid@server:443?type=tcp#名称"></textarea>
          </div>
          <div v-else>
            <label class="admin-label">订阅地址（每行一个）</label>
            <textarea v-model="importSubUrls" class="admin-input w-full h-32 font-mono text-xs" placeholder="https://example.com/subscribe/xxx"></textarea>
            <div class="grid grid-cols-2 gap-3 mt-2">
              <div><label class="admin-label">包含关键词(逗号分隔)</label><input v-model="importInclude" class="admin-input w-full" placeholder="香港,日本" /></div>
              <div><label class="admin-label">排除关键词(逗号分隔)</label><input v-model="importExclude" class="admin-input w-full" placeholder="过期,官网" /></div>
            </div>
          </div>
          <label class="flex items-center gap-2 text-sm">
            <input type="checkbox" v-model="importDeleteOld" class="rounded" />
            <span>导入前删除旧的普通节点</span>
          </label>
        </div>
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showImportModal = false" class="admin-btn-secondary">取消</button>
          <button @click="handleImport" :disabled="importLoading" class="admin-btn">{{ importLoading ? '导入中...' : '开始导入' }}</button>
        </div>
        <div v-if="importMsg" class="mt-3 p-2 rounded text-sm" :class="importMsgType === 'error' ? 'bg-red-50 text-red-600' : 'bg-green-50 text-green-600'">{{ importMsg }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const items = ref([])
const showModal = ref(false)
const showImportModal = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const search = ref('')
const filterGroup = ref('')
const filterLineType = ref('')
const filterStatus = ref('')
const filterCountry = ref('')
const selectedIds = ref([])

// Import state
const importMode = ref('links')
const importLinks = ref('')
const importSubUrls = ref('')
const importInclude = ref('')
const importExclude = ref('')
const importDeleteOld = ref(false)
const importLoading = ref(false)
const importMsg = ref('')
const importMsgType = ref('success')

const defaultForm = { name: '', host: '', port: 443, method: '', protocol: 'vless',
  obfs: '', obfs_param: '', group: '', country: '', city: '',
  status: 'online', sort: 0, tags: '', line_type: 'normal', config: '', is_manual: 1 }
const form = ref({ ...defaultForm })

const groups = computed(() => [...new Set(items.value.map(s => s.group).filter(Boolean))])
const countries = computed(() => [...new Set(items.value.map(s => s.country).filter(Boolean))].sort())

const allSelected = computed(() => filtered.value.length > 0 && filtered.value.every(s => selectedIds.value.includes(s.id)))

const filtered = computed(() => {
  return items.value.filter(s => {
    if (search.value) {
      const q = search.value.toLowerCase()
      if (!s.name.toLowerCase().includes(q) && !s.host.toLowerCase().includes(q) && !(s.country || '').toLowerCase().includes(q)) return false
    }
    if (filterGroup.value && s.group !== filterGroup.value) return false
    if (filterLineType.value && s.line_type !== filterLineType.value) return false
    if (filterStatus.value && s.status !== filterStatus.value) return false
    if (filterCountry.value && s.country !== filterCountry.value) return false
    return true
  })
})

function toggleAll() {
  if (allSelected.value) { selectedIds.value = [] }
  else { selectedIds.value = filtered.value.map(s => s.id) }
}

function parseTags(t) { return t ? t.split(',').map(s => s.trim()).filter(Boolean) : [] }
function lineLabel(t) { return { normal: '普通', dedicated: '专线', iplc: 'IPLC', iepl: 'IEPL', relay: '中转' }[t] || t || '普通' }
function lineClass(t) {
  return { iplc: 'bg-orange-100 dark:bg-orange-900/30 text-orange-600', iepl: 'bg-purple-100 dark:bg-purple-900/30 text-purple-600',
    relay: 'bg-cyan-100 dark:bg-cyan-900/30 text-cyan-600', dedicated: 'bg-amber-100 dark:bg-amber-900/30 text-amber-600',
    normal: 'bg-gray-100 dark:bg-gray-800 text-gray-500' }[t] || 'bg-gray-100 dark:bg-gray-800 text-gray-500'
}

async function loadItems() {
  try { const res = await adminAPI.getServers(); items.value = res.data || [] } catch (e) { console.error(e) }
}
function openCreate() { form.value = { ...defaultForm }; isEdit.value = false; showModal.value = true }
function editItem(s) { form.value = { ...s }; isEdit.value = true; showModal.value = true }
function copyItem(s) {
  const copy = { ...s, name: s.name + ' (副本)' }
  delete copy.id; delete copy.created_at
  form.value = copy; isEdit.value = false; showModal.value = true
}
async function saveItem() {
  saving.value = true
  try {
    if (isEdit.value) { await adminAPI.updateServer(form.value.id, form.value) }
    else { await adminAPI.createServer(form.value) }
    showModal.value = false; loadItems()
  } catch (e) { alert('保存失败') }
  saving.value = false
}
async function deleteItem(s) {
  if (!confirm(`确定删除节点 "${s.name}"？`)) return
  try { await adminAPI.deleteServer(s.id); loadItems() } catch (e) { alert('删除失败') }
}

async function batchAction(action) {
  if (!selectedIds.value.length) return
  const label = { online: '上线', offline: '下线', delete: '删除' }[action]
  if (!confirm(`确定${label} ${selectedIds.value.length} 个节点？`)) return
  try {
    await adminAPI.batchServers({ ids: selectedIds.value, action })
    selectedIds.value = []
    loadItems()
  } catch (e) { alert('操作失败') }
}

async function handleImport() {
  importLoading.value = true
  importMsg.value = ''
  try {
    if (importMode.value === 'links') {
      const linkList = importLinks.value.split('\n').map(s => s.trim()).filter(Boolean)
      if (!linkList.length) { importMsg.value = '请输入节点链接'; importMsgType.value = 'error'; importLoading.value = false; return }
      // First collect/parse the links via collectNodes
      const collectRes = await adminAPI.collectNodes({ urls: ['data:text/plain;base64,' + btoa(unescape(encodeURIComponent(linkList.join('\n'))))] })
      const nodes = collectRes.data || []
      if (!nodes.length) { importMsg.value = '未解析到有效节点'; importMsgType.value = 'error'; importLoading.value = false; return }
      const importRes = await adminAPI.importNodes({ nodes, delete_old: importDeleteOld.value })
      importMsg.value = importRes.message || `导入完成`
      importMsgType.value = 'success'
      importLinks.value = ''
      loadItems()
    } else {
      const urls = importSubUrls.value.split('\n').map(s => s.trim()).filter(Boolean)
      if (!urls.length) { importMsg.value = '请输入订阅地址'; importMsgType.value = 'error'; importLoading.value = false; return }
      const collectRes = await adminAPI.collectNodes({ urls, include_keywords: importInclude.value, exclude_keywords: importExclude.value })
      const nodes = collectRes.data || []
      if (!nodes.length) { importMsg.value = '未采集到有效节点'; importMsgType.value = 'error'; importLoading.value = false; return }
      const importRes = await adminAPI.importNodes({ nodes, delete_old: importDeleteOld.value })
      importMsg.value = importRes.message || `导入完成`
      importMsgType.value = 'success'
      importSubUrls.value = ''
      loadItems()
    }
  } catch (e) {
    importMsg.value = '导入失败: ' + (e.response?.data?.message || e.message)
    importMsgType.value = 'error'
  }
  importLoading.value = false
}

onMounted(loadItems)
</script>
