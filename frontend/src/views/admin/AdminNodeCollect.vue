<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">节点采集</h2>
      <div class="flex gap-2">
        <button @click="saveConfig" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存配置' }}</button>
        <button @click="runCollect" class="admin-btn bg-green-600 hover:bg-green-700" :disabled="collecting">{{ collecting ? '采集中...' : '立即采集' }}</button>
      </div>
    </div>

    <!-- 统计 -->
    <div class="grid grid-cols-3 gap-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 text-center">
        <div class="text-2xl font-bold text-primary">{{ cfg.node_count || 0 }}</div>
        <div class="text-xs text-gray-400 mt-1">已采集节点</div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 text-center">
        <div class="text-2xl font-bold" :class="cfg.enable_schedule === '1' ? 'text-green-500' : 'text-gray-400'">{{ cfg.enable_schedule === '1' ? '已启用' : '未启用' }}</div>
        <div class="text-xs text-gray-400 mt-1">定时采集</div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4 text-center">
        <div class="text-sm font-bold text-gray-600 dark:text-gray-300">{{ cfg.last_update || '从未' }}</div>
        <div class="text-xs text-gray-400 mt-1">上次采集</div>
      </div>
    </div>

    <!-- 采集配置 -->
    <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
      <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">采集源配置</h3>
      <div>
        <label class="admin-label">订阅地址 (每行一个URL)</label>
        <textarea v-model="cfg.urls" class="admin-input w-full font-mono text-xs" rows="6" placeholder="https://example.com/sub1&#10;https://example.com/sub2"></textarea>
      </div>
      <div>
        <label class="admin-label">过滤关键词 (每行一个，包含关键词的节点将被排除)</label>
        <textarea v-model="cfg.filter_keywords" class="admin-input w-full font-mono text-xs" rows="3" placeholder="过期&#10;测试&#10;免费"></textarea>
      </div>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label class="admin-label">定时采集</label>
          <select v-model="cfg.enable_schedule" class="admin-input w-full">
            <option value="1">启用</option>
            <option value="0">禁用</option>
          </select>
        </div>
        <div>
          <label class="admin-label">采集间隔</label>
          <select v-model="cfg.interval" class="admin-input w-full">
            <option value="1800">30 分钟</option>
            <option value="3600">1 小时</option>
            <option value="7200">2 小时</option>
            <option value="14400">4 小时</option>
            <option value="21600">6 小时</option>
            <option value="43200">12 小时</option>
            <option value="86400">24 小时</option>
          </select>
        </div>
      </div>
    </div>

    <div v-if="collectResult" class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-4">
      <div class="text-sm" :class="collectError ? 'text-red-500' : 'text-green-600'">{{ collectResult }}</div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminAPI } from '../../api'

const cfg = ref({ urls: '', filter_keywords: '', enable_schedule: '0', interval: '3600', last_update: '', node_count: 0 })
const saving = ref(false)
const collecting = ref(false)
const collectResult = ref('')
const collectError = ref(false)

async function loadConfig() {
  try {
    const res = await adminAPI.getCollectConfig()
    const d = res.data || res
    cfg.value = { ...cfg.value, ...d }
  } catch (e) { console.error(e) }
}

async function saveConfig() {
  saving.value = true
  try {
    await adminAPI.updateCollectConfig(cfg.value)
    collectResult.value = '配置已保存'
    collectError.value = false
  } catch (e) {
    collectResult.value = '保存失败'
    collectError.value = true
  }
  saving.value = false
}

async function runCollect() {
  collecting.value = true
  collectResult.value = ''
  try {
    const res = await adminAPI.autoCollectNodes()
    collectResult.value = res.message || `采集完成，导入 ${res.data?.imported || 0} 个节点`
    collectError.value = false
    loadConfig()
  } catch (e) {
    collectResult.value = e.response?.data?.message || '采集失败'
    collectError.value = true
  }
  collecting.value = false
}

onMounted(loadConfig)
</script>
