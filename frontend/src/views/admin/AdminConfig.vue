<template>
  <div class="space-y-4">
    <div class="flex justify-between items-center">
      <h2 class="font-bold">系统设置</h2>
      <button @click="saveAll" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存所有设置' }}</button>
    </div>

    <!-- Tab Navigation -->
    <div class="flex gap-1 bg-gray-100 dark:bg-gray-800 rounded-lg p-1 overflow-x-auto">
      <button v-for="tab in tabs" :key="tab.key" @click="activeTab = tab.key"
        :class="['px-3 py-1.5 rounded-md text-sm whitespace-nowrap transition-colors', activeTab === tab.key ? 'bg-white dark:bg-gray-900 text-primary font-medium shadow-sm' : 'text-gray-500 hover:text-gray-700']">
        {{ tab.label }}
      </button>
    </div>

    <div v-if="loading" class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-8 text-center text-gray-400">加载中...</div>

    <!-- 站点设置 -->
    <div v-show="activeTab === 'site'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">基本信息</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">站点名称</label><input v-model="cfg.site_name" class="admin-input w-full" /></div>
          <div><label class="admin-label">站点地址</label><input v-model="cfg.site_url" class="admin-input w-full" placeholder="https://example.com" /></div>
          <div class="md:col-span-2"><label class="admin-label">站点描述</label><input v-model="cfg.site_description" class="admin-input w-full" /></div>
          <div><label class="admin-label">Logo URL</label><input v-model="cfg.site_logo" class="admin-input w-full" placeholder="https://..." /></div>
          <div><label class="admin-label">Favicon URL</label><input v-model="cfg.site_favicon" class="admin-input w-full" /></div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">货币与计费</h3>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div><label class="admin-label">货币</label>
            <select v-model="cfg.currency" class="admin-input w-full">
              <option value="CNY">CNY (人民币)</option>
              <option value="USD">USD (美元)</option>
              <option value="EUR">EUR (欧元)</option>
            </select>
          </div>
          <div><label class="admin-label">货币符号</label><input v-model="cfg.currency_symbol" class="admin-input w-full" /></div>
          <div><label class="admin-label">佣金比例(%)</label><input v-model="cfg.commission_rate" type="number" class="admin-input w-full" /></div>
        </div>
      </div>
    </div>

    <!-- 注册设置 -->
    <div v-show="activeTab === 'register'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">注册控制</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">开放注册</label>
            <select v-model="cfg.register_enabled" class="admin-input w-full">
              <option value="1">开启</option>
              <option value="0">关闭</option>
            </select>
          </div>
          <div><label class="admin-label">邮箱验证</label>
            <select v-model="cfg.email_verify" class="admin-input w-full">
              <option value="1">需要验证</option>
              <option value="0">无需验证</option>
            </select>
          </div>
          <div><label class="admin-label">邀请码注册</label>
            <select v-model="cfg.invite_only" class="admin-input w-full">
              <option value="0">不需要邀请码</option>
              <option value="1">必须邀请码</option>
            </select>
          </div>
          <div><label class="admin-label">注册试用(天)</label><input v-model="cfg.trial_days" type="number" class="admin-input w-full" placeholder="0=不试用" /></div>

          <div><label class="admin-label">IP注册限制(同IP)</label><input v-model="cfg.register_ip_limit" type="number" class="admin-input w-full" placeholder="0=不限" /></div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">邮箱白名单</h3>
        <div><label class="admin-label">允许注册的邮箱后缀(每行一个)</label>
          <textarea v-model="cfg.email_whitelist" class="admin-input w-full font-mono text-xs" rows="4" placeholder="gmail.com&#10;outlook.com&#10;qq.com"></textarea>
        </div>
        <p class="text-xs text-gray-400">留空表示不限制邮箱后缀</p>
      </div>
    </div>

    <!-- 订阅设置 -->
    <div v-show="activeTab === 'subscribe'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">订阅链接</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div class="md:col-span-2"><label class="admin-label">订阅域名(用于生成订阅链接)</label><input v-model="cfg.subscribe_domain" class="admin-input w-full" placeholder="sub.example.com" /></div>
          <div><label class="admin-label">订阅路径前缀</label><input v-model="cfg.subscribe_path" class="admin-input w-full" placeholder="/sub/" /></div>
          <div><label class="admin-label">单次订阅获取节点数</label><input v-model="cfg.subscribe_max_nodes" type="number" class="admin-input w-full" placeholder="0=全部" /></div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">订阅格式</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">Clash 订阅</label>
            <select v-model="cfg.sub_clash" class="admin-input w-full"><option value="1">启用</option><option value="0">禁用</option></select>
          </div>
          <div><label class="admin-label">V2Ray 订阅</label>
            <select v-model="cfg.sub_v2ray" class="admin-input w-full"><option value="1">启用</option><option value="0">禁用</option></select>
          </div>
          <div><label class="admin-label">Surge 订阅</label>
            <select v-model="cfg.sub_surge" class="admin-input w-full"><option value="1">启用</option><option value="0">禁用</option></select>
          </div>
          <div><label class="admin-label">Shadowrocket 订阅</label>
            <select v-model="cfg.sub_shadowrocket" class="admin-input w-full"><option value="1">启用</option><option value="0">禁用</option></select>
          </div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">到期处理</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">到期处理方式</label>
            <select v-model="cfg.expire_action" class="admin-input w-full">
              <option value="suspend">暂停账户</option>
              <option value="delete">删除数据</option>
            </select>
          </div>
        </div>
      </div>
    </div>

    <!-- 邮件设置 -->
    <div v-show="activeTab === 'email'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">SMTP 配置</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">SMTP 服务器</label><input v-model="cfg.smtp_host" class="admin-input w-full" placeholder="smtp.gmail.com" /></div>
          <div><label class="admin-label">SMTP 端口</label><input v-model="cfg.smtp_port" type="number" class="admin-input w-full" placeholder="587" /></div>
          <div><label class="admin-label">SMTP 用户名</label><input v-model="cfg.smtp_user" class="admin-input w-full" /></div>
          <div><label class="admin-label">SMTP 密码</label><input v-model="cfg.smtp_pass" type="password" class="admin-input w-full" /></div>
          <div><label class="admin-label">发件人名称</label><input v-model="cfg.smtp_from_name" class="admin-input w-full" placeholder="肯の机" /></div>
          <div><label class="admin-label">加密方式</label>
            <select v-model="cfg.smtp_encryption" class="admin-input w-full">
              <option value="tls">TLS</option>
              <option value="ssl">SSL</option>
              <option value="none">无</option>
            </select>
          </div>
        </div>
        <button @click="testEmail" class="admin-btn-secondary text-sm" :disabled="testingEmail">{{ testingEmail ? '发送中...' : '发送测试邮件' }}</button>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">邮件通知开关</h3>
        <p class="text-xs text-gray-400">控制各类邮件是否自动发送给用户</p>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">欢迎邮件</label>
            <select v-model="cfg.email_notify_welcome" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
          <div><label class="admin-label">订单支付通知</label>
            <select v-model="cfg.email_notify_order_paid" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
          <div><label class="admin-label">订阅信息邮件</label>
            <select v-model="cfg.email_notify_subscription_info" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
          <div><label class="admin-label">订阅重置通知</label>
            <select v-model="cfg.email_notify_subscription_reset" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
          <div><label class="admin-label">到期提醒</label>
            <select v-model="cfg.email_notify_expiry_reminder" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
          <div><label class="admin-label">密码修改通知</label>
            <select v-model="cfg.email_notify_password_changed" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
        </div>
      </div>
    </div>

    <!-- 通知设置 -->
    <div v-show="activeTab === 'notify'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">Telegram Bot</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">Bot Token</label><input v-model="cfg.telegram_bot_token" class="admin-input w-full" placeholder="123456:ABC-DEF..." /></div>
          <div><label class="admin-label">Chat ID</label><input v-model="cfg.telegram_chat_id" class="admin-input w-full" /></div>
          <div><label class="admin-label">新订单通知</label>
            <select v-model="cfg.notify_new_order" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
          <div><label class="admin-label">新工单通知</label>
            <select v-model="cfg.notify_new_ticket" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>
        </div>
      </div>
    </div>

    <!-- 安全设置 -->
    <div v-show="activeTab === 'security'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">安全策略</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">登录失败锁定次数</label><input v-model="cfg.login_fail_limit" type="number" class="admin-input w-full" placeholder="5" /></div>
          <div><label class="admin-label">锁定时间(分钟)</label><input v-model="cfg.login_lock_minutes" type="number" class="admin-input w-full" placeholder="30" /></div>
          <div><label class="admin-label">同时在线设备数</label><input v-model="cfg.max_devices" type="number" class="admin-input w-full" placeholder="0=不限" /></div>
          <div><label class="admin-label">API 限流(次/分钟)</label><input v-model="cfg.api_rate_limit" type="number" class="admin-input w-full" placeholder="60" /></div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">防滥用</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div><label class="admin-label">禁止多开</label>
            <select v-model="cfg.prevent_multi" class="admin-input w-full"><option value="1">开启</option><option value="0">关闭</option></select>
          </div>

        </div>
      </div>
    </div>

    <!-- 服务条款 & 隐私政策 -->
    <div v-show="activeTab === 'legal'" class="space-y-4">
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">服务条款</h3>
        <textarea v-model="cfg.tos_content" class="admin-input w-full font-mono text-xs" rows="10" placeholder="支持 Markdown 格式"></textarea>
      </div>
      <div class="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 p-5 space-y-4">
        <h3 class="font-medium text-sm border-b border-gray-100 dark:border-gray-800 pb-2">隐私政策</h3>
        <textarea v-model="cfg.privacy_content" class="admin-input w-full font-mono text-xs" rows="10" placeholder="支持 Markdown 格式"></textarea>
      </div>
    </div>

    <!-- 底部保存 -->
    <div class="flex justify-end">
      <button @click="saveAll" class="admin-btn" :disabled="saving">{{ saving ? '保存中...' : '保存所有设置' }}</button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { adminAPI } from '@/api'

const activeTab = ref('site')
const loading = ref(true)
const saving = ref(false)
const testingEmail = ref(false)

const tabs = [
  { key: 'site', label: '站点设置' },
  { key: 'register', label: '注册设置' },
  { key: 'subscribe', label: '订阅设置' },
  { key: 'email', label: '邮件设置' },
  { key: 'notify', label: '通知设置' },
  { key: 'security', label: '安全设置' },
  { key: 'legal', label: '条款与政策' },
]

// 所有配置项的默认值
const cfg = ref({
  site_name: '', site_url: '', site_description: '', site_logo: '', site_favicon: '',
  currency: 'CNY', currency_symbol: '￥', commission_rate: '10',
  register_enabled: '1', email_verify: '0', invite_only: '0', trial_days: '0',
  register_ip_limit: '0', email_whitelist: '',
  subscribe_domain: '', subscribe_path: '/sub/', subscribe_max_nodes: '0',
  sub_clash: '1', sub_v2ray: '1', sub_surge: '0', sub_shadowrocket: '1',
  expire_action: 'suspend',
  smtp_host: '', smtp_port: '587', smtp_user: '', smtp_pass: '', smtp_from_name: '', smtp_encryption: 'tls',
  email_notify_welcome: '1', email_notify_order_paid: '1', email_notify_subscription_info: '1',
  email_notify_subscription_reset: '1', email_notify_expiry_reminder: '1', email_notify_password_changed: '1',
  telegram_bot_token: '', telegram_chat_id: '', notify_new_order: '1', notify_new_ticket: '1',
  login_fail_limit: '5', login_lock_minutes: '30', max_devices: '0', api_rate_limit: '60',
  prevent_multi: '0',
  tos_content: '', privacy_content: '',
})

async function loadConfig() {
  loading.value = true
  try {
    const res = await adminAPI.getConfig()
    const list = res.data || []
    // 将 key-value 数组映射到 cfg 对象
    for (const item of list) {
      if (item.key in cfg.value) {
        cfg.value[item.key] = item.value
      }
    }
  } catch (e) { console.error(e) }
  loading.value = false
}

async function saveAll() {
  saving.value = true
  try {
    const items = Object.entries(cfg.value).map(([key, value]) => ({ key, value: String(value) }))
    await adminAPI.updateConfig({ items })
    alert('设置已保存')
  } catch (e) { alert('保存失败') }
  saving.value = false
}

async function testEmail() {
  testingEmail.value = true
  try {
    await adminAPI.testEmail()
    alert('测试邮件已发送')
  } catch (e) { alert('发送失败，请检查SMTP配置') }
  testingEmail.value = false
}

onMounted(loadConfig)
</script>
