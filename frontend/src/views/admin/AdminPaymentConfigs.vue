<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">支付配置</h2>
      <button @click="openCreate" class="admin-btn">+ 新建支付方式</button>
    </div>

    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 dark:bg-gray-800/50">
          <tr>
            <th class="admin-th">ID</th>
            <th class="admin-th">名称</th>
            <th class="admin-th">类型</th>
            <th class="admin-th">图标</th>
            <th class="admin-th">排序</th>
            <th class="admin-th">状态</th>
            <th class="admin-th">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in items" :key="p.id" class="border-t border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30">
            <td class="admin-td">{{ p.id }}</td>
            <td class="admin-td font-medium">{{ p.name }}</td>
            <td class="admin-td">{{ typeMap[p.type]?.label || p.type }}</td>
            <td class="admin-td">{{ p.icon || '-' }}</td>
            <td class="admin-td">{{ p.sort }}</td>
            <td class="admin-td"><span :class="p.status === 'active' ? 'text-green-500' : 'text-red-500'">{{ p.status === 'active' ? '启用' : '禁用' }}</span></td>
            <td class="admin-td">
              <button @click="editItem(p)" class="text-blue-500 text-xs mr-2">编辑</button>
              <button @click="deleteItem(p)" class="text-red-500 text-xs">删除</button>
            </td>
          </tr>
          <tr v-if="!items.length"><td colspan="7" class="admin-td text-center text-gray-400">暂无支付方式</td></tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showModal = false">
      <div class="bg-white dark:bg-gray-900 rounded-xl p-6 w-full max-w-lg mx-4 border border-gray-200 dark:border-gray-800 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold mb-4">{{ isEdit ? '编辑支付方式' : '新建支付方式' }}</h3>
        <div class="space-y-3">
          <div><label class="admin-label">名称</label><input v-model="form.name" class="admin-input w-full" /></div>
          <div><label class="admin-label">类型</label>
            <select v-model="form.type" class="admin-input w-full" @change="onTypeChange">
              <option v-for="(v, k) in typeMap" :key="k" :value="k">{{ v.label }}</option>
            </select>
          </div>
          <div v-if="currentFields.length" class="space-y-3 border-t border-gray-200 dark:border-gray-700 pt-3">
            <div v-for="f in currentFields" :key="f.key">
              <label class="admin-label">{{ f.label }}</label>
              <select v-if="f.options" v-model="configData[f.key]" class="admin-input w-full">
                <option v-for="o in f.options" :key="o" :value="o">{{ o }}</option>
              </select>
              <textarea v-else-if="f.textarea" v-model="configData[f.key]" class="admin-input w-full" rows="3" :placeholder="f.placeholder || ''" />
              <input v-else v-model="configData[f.key]" class="admin-input w-full" :placeholder="f.placeholder || ''" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div><label class="admin-label">图标</label><input v-model="form.icon" class="admin-input w-full" /></div>
            <div><label class="admin-label">排序</label><input v-model.number="form.sort" type="number" class="admin-input w-full" /></div>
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
import { ref, computed, onMounted } from 'vue'
import { adminAPI } from '@/api'

const typeMap = {
  alipay:  { label: '支付宝当面付', fields: [
    { key: 'app_id', label: 'App ID' }, { key: 'private_key', label: '应用私钥', textarea: true },
    { key: 'alipay_public_key', label: '支付宝公钥', textarea: true }, { key: 'notify_url', label: '回调地址' }
  ]},
  codepay: { label: '码支付', fields: [
    { key: 'api_url', label: 'API 地址' }, { key: 'merchant_id', label: '商户ID' },
    { key: 'api_key', label: 'API 密钥' }, { key: 'notify_url', label: '回调地址' }
  ]},
  yipay:   { label: '易支付', fields: [
    { key: 'api_url', label: 'API 地址' }, { key: 'merchant_id', label: '商户ID' },
    { key: 'api_key', label: 'API 密钥' }, { key: 'notify_url', label: '回调地址' }
  ]},
  wechat:  { label: '微信支付', fields: [
    { key: 'app_id', label: 'App ID' }, { key: 'mch_id', label: '商户号' },
    { key: 'api_key', label: 'API 密钥' }, { key: 'notify_url', label: '回调地址' }
  ]},
  stripe:  { label: 'Stripe', fields: [
    { key: 'publishable_key', label: 'Publishable Key' }, { key: 'secret_key', label: 'Secret Key' },
    { key: 'webhook_secret', label: 'Webhook Secret' }, { key: 'notify_url', label: '回调地址' }
  ]},
  usdt:    { label: 'USDT', fields: [
    { key: 'wallet_address', label: '钱包地址' },
    { key: 'network', label: '网络', options: ['TRC20', 'ERC20'] },
    { key: 'exchange_rate', label: '汇率', placeholder: '如 7.2' }
  ]},
  manual:  { label: '手动支付', fields: [
    { key: 'payment_info', label: '支付说明', textarea: true },
    { key: 'qrcode_url', label: '收款码图片URL' }
  ]}
}

const items = ref([])
const showModal = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const form = ref({ name: '', type: 'alipay', icon: '', sort: 0, status: 'active' })
const configData = ref({})

const currentFields = computed(() => typeMap[form.value.type]?.fields || [])

function initConfigData() {
  const data = {}
  currentFields.value.forEach(f => { data[f.key] = configData.value[f.key] || '' })
  configData.value = data
}

function onTypeChange() { configData.value = {}; initConfigData() }

function openCreate() {
  form.value = { name: '', type: 'alipay', icon: '', sort: 0, status: 'active' }
  configData.value = {}
  initConfigData()
  isEdit.value = false
  showModal.value = true
}

function editItem(p) {
  form.value = { id: p.id, name: p.name, type: p.type, icon: p.icon, sort: p.sort, status: p.status }
  try { configData.value = typeof p.config === 'string' ? JSON.parse(p.config) : (p.config || {}) } catch { configData.value = {} }
  initConfigData()
  isEdit.value = true
  showModal.value = true
}

async function saveItem() {
  saving.value = true
  try {
    const payload = { ...form.value, config: JSON.stringify(configData.value) }
    if (isEdit.value) await adminAPI.updatePaymentConfig(payload.id, payload)
    else await adminAPI.createPaymentConfig(payload)
    showModal.value = false; loadItems()
  } catch { alert('保存失败') }
  saving.value = false
}

async function deleteItem(p) {
  if (!confirm(`确定删除支付方式 "${p.name}"？`)) return
  try { await adminAPI.deletePaymentConfig(p.id); loadItems() } catch { alert('删除失败') }
}

async function loadItems() {
  try { const res = await adminAPI.getPaymentConfigs(); items.value = res.data || [] } catch (e) { console.error(e) }
}

onMounted(loadItems)
</script>
