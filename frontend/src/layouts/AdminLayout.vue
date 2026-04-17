<template>
  <div class="flex h-screen overflow-hidden bg-gray-50 dark:bg-gray-950">
    <!-- Mobile overlay -->
    <div v-if="sidebarOpen" class="fixed inset-0 z-40 bg-black/50 lg:hidden" @click="sidebarOpen = false"></div>

    <!-- Sidebar -->
    <aside :class="[
      'fixed inset-y-0 left-0 z-50 w-60 transform bg-gray-900 text-white transition-transform duration-300 lg:relative lg:translate-x-0',
      sidebarOpen ? 'translate-x-0' : '-translate-x-full'
    ]">
      <div class="flex flex-col h-full">
        <!-- Logo -->
        <div class="flex items-center gap-3 px-5 py-4 border-b border-white/10">
          <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold text-sm">肯</div>
          <div>
            <div class="font-bold text-sm leading-tight">肯の机</div>
            <div class="text-[10px] text-gray-400">管理后台</div>
          </div>
        </div>

        <!-- Nav -->
        <nav class="flex-1 overflow-y-auto py-3 px-2 space-y-0.5">
          <router-link to="/admin/dashboard" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zm10 0a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zm10 0a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"/></svg>
            <span>仪表盘</span>
          </router-link>

          <!-- 用户与订单 -->
          <div class="pt-3 pb-1 px-3 text-[10px] font-medium text-gray-500 uppercase tracking-wider">用户与订单</div>
          <router-link to="/admin/users" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197m13.5-9a2.5 2.5 0 11-5 0 2.5 2.5 0 015 0z"/></svg>
            <span>用户管理</span>
          </router-link>
          <router-link to="/admin/orders" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"/></svg>
            <span>订单管理</span>
          </router-link>
          <router-link to="/admin/tickets" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z"/></svg>
            <span>工单管理</span>
          </router-link>

          <!-- 套餐与订阅 -->
          <div class="pt-3 pb-1 px-3 text-[10px] font-medium text-gray-500 uppercase tracking-wider">套餐与订阅</div>
          <router-link to="/admin/subscriptions" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"/></svg>
            <span>订阅管理</span>
          </router-link>
          <router-link to="/admin/plans" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"/></svg>
            <span>套餐管理</span>
          </router-link>
          <router-link to="/admin/servers" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2"/></svg>
            <span>节点管理</span>
          </router-link>
          <router-link to="/admin/node-collect" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"/></svg>
            <span>节点采集</span>
          </router-link>
          <router-link to="/admin/dedicated-nodes" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"/></svg>
            <span>专线导入</span>
          </router-link>
          <router-link to="/admin/coupons" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 5v2m0 4v2m0 4v2M5 5a2 2 0 00-2 2v3a2 2 0 110 4v3a2 2 0 002 2h14a2 2 0 002-2v-3a2 2 0 110-4V7a2 2 0 00-2-2H5z"/></svg>
            <span>优惠券管理</span>
          </router-link>

          <!-- 财务 -->
          <div class="pt-3 pb-1 px-3 text-[10px] font-medium text-gray-500 uppercase tracking-wider">财务</div>
          <router-link to="/admin/payment-configs" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z"/></svg>
            <span>支付配置</span>
          </router-link>

          <!-- 内容 -->
          <div class="pt-3 pb-1 px-3 text-[10px] font-medium text-gray-500 uppercase tracking-wider">内容</div>
          <router-link to="/admin/announcements" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z"/></svg>
            <span>公告管理</span>
          </router-link>
          <router-link to="/admin/documents" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>
            <span>文档管理</span>
          </router-link>
          <router-link to="/admin/knowledge" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253"/></svg>
            <span>知识库</span>
          </router-link>


          <!-- 系统 -->
          <div class="pt-3 pb-1 px-3 text-[10px] font-medium text-gray-500 uppercase tracking-wider">系统</div>
          <router-link to="/admin/config" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>
            <span>系统配置</span>
          </router-link>
          <router-link to="/admin/email-queue" class="admin-nav" active-class="admin-nav-active" @click="sidebarOpen = false">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z"/></svg>
            <span>邮件队列</span>
          </router-link>




        </nav>

        <!-- Bottom -->
        <div class="border-t border-white/10 p-3">
          <router-link to="/dashboard" class="admin-nav text-gray-400 hover:text-white">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 17l-5-5m0 0l5-5m-5 5h12"/></svg>
            <span>返回用户面板</span>
          </router-link>
        </div>
      </div>
    </aside>

    <!-- Main -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <!-- Top bar -->
      <header class="h-14 flex items-center justify-between px-4 bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-800 shrink-0">
        <button class="lg:hidden p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-800" @click="sidebarOpen = !sidebarOpen">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"/></svg>
        </button>
        <div class="text-sm font-medium text-gray-500">{{ pageTitle }}</div>
        <div class="flex items-center gap-3">
          <span class="text-xs text-gray-400">{{ userEmail }}</span>
          <button @click="handleLogout" class="text-xs text-red-500 hover:text-red-600">退出</button>
        </div>
      </header>

      <!-- Content -->
      <main class="flex-1 overflow-y-auto p-4 md:p-6">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const sidebarOpen = ref(false)

const userEmail = computed(() => authStore.user?.email || '')

const titleMap = {
  'AdminDashboard': '仪表盘',
  'AdminUsers': '用户管理',
  'AdminOrders': '订单管理',
  'AdminTickets': '工单管理',
  'AdminTicketDetail': '工单详情',
  'AdminPlans': '套餐管理',
  'AdminServers': '节点管理',
  'AdminNodeCollect': '节点采集',
  'AdminDedicatedNodes': '专线导入',
  'AdminCoupons': '优惠券管理',
  'AdminPaymentConfigs': '支付配置',
  'AdminSubscriptions': '订阅管理',
  'AdminAnnouncements': '公告管理',
  'AdminDocuments': '文档管理',
  'AdminKnowledge': '知识库管理',
  'AdminConfig': '系统配置',
  'AdminEmailQueue': '邮件队列',

}
const pageTitle = computed(() => titleMap[route.name] || '管理后台')

const handleLogout = () => {
  authStore.logout()
  router.push('/auth/')
}
</script>

<style scoped>
.admin-nav {
  @apply flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm text-gray-300 transition-all duration-150;
}
.admin-nav:hover {
  @apply bg-white/5 text-white;
}
.admin-nav-active {
  @apply bg-primary/20 text-white font-medium;
}
</style>
