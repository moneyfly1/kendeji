<template>
  <div class="flex h-screen overflow-hidden">
    <!-- Mobile overlay -->
    <div v-if="sidebarOpen" class="fixed inset-0 z-40 bg-black/50 lg:hidden" @click="sidebarOpen = false"></div>

    <!-- Sidebar -->
    <aside :class="[
      'fixed inset-y-0 left-0 z-50 w-64 transform bg-white/80 dark:bg-gray-900/90 backdrop-blur-xl border-r border-primary/10 dark:border-white/5 transition-transform duration-300 lg:relative lg:translate-x-0',
      sidebarOpen ? 'translate-x-0' : '-translate-x-full'
    ]">
      <div class="flex flex-col h-full">
        <!-- Logo -->
        <div class="flex items-center gap-3 px-6 py-5 border-b border-primary/10 dark:border-white/5">
          <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold text-lg shadow-rose">肯</div>
          <div>
            <div class="font-display font-bold text-lg leading-tight">肯の机</div>
            <div class="text-xs text-muted-foreground">不将就</div>
          </div>
        </div>

        <!-- Nav -->
        <nav class="flex-1 overflow-y-auto px-3 py-4 space-y-6">
          <!-- Dashboard -->
          <div>
            <router-link to="/dashboard" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-4 0a1 1 0 01-1-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 01-1 1" /></svg>
              <span>{{ t('components.menu.dashboard') }}</span>
            </router-link>
          </div>

          <!-- Personal -->
          <div>
            <div class="nav-group-title">{{ t('components.menu.personal') }}</div>
            <router-link to="/profile" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" /></svg>
              <span>{{ t('components.menu.profile') }}</span>
            </router-link>
          </div>

          <!-- Server Management -->
          <div>
            <div class="nav-group-title">{{ t('components.menu.server') }}</div>
            <router-link to="/subscribe" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2" /></svg>
              <span>{{ t('components.menu.subscribe') }}</span>
            </router-link>
          </div>

          <!-- Commerce -->
          <div>
            <div class="nav-group-title">{{ t('components.menu.finance') }}</div>
            <router-link to="/order" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" /></svg>
              <span>{{ t('components.menu.order') }}</span>
            </router-link>
            <router-link to="/wallet" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" /></svg>
              <span>{{ t('components.menu.wallet') }}</span>
            </router-link>
            <router-link to="/affiliate" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
              <span>{{ t('components.menu.affiliate') }}</span>
            </router-link>
          </div>

          <!-- Users & Support -->
          <div>
            <div class="nav-group-title">{{ t('components.menu.help') }}</div>
            <router-link to="/document" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
              <span>{{ t('components.menu.document') }}</span>
            </router-link>
            <router-link to="/announcement" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" /></svg>
              <span>{{ t('components.menu.announcement') }}</span>
            </router-link>
            <router-link to="/ticket" class="nav-item" active-class="nav-item-active" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" /></svg>
              <span>{{ t('components.menu.ticket') }}</span>
            </router-link>
          </div>

          <!-- Admin Entry -->
          <div v-if="authStore.user?.is_admin" class="mt-2 pt-2 border-t border-primary/10 dark:border-white/5">
            <router-link to="/admin/dashboard" class="nav-item text-primary" @click="sidebarOpen = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" /><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /></svg>
              <span>管理后台</span>
            </router-link>
          </div>
        </nav>

        <!-- Logout -->
        <div class="px-3 py-4 border-t border-primary/10 dark:border-white/5">
          <button @click="handleLogout" class="nav-item w-full text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" /></svg>
            <span>{{ t('components.menu.logout') }}</span>
          </button>
        </div>
      </div>
    </aside>

    <!-- Main content -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <!-- Top bar -->
      <header class="h-16 flex items-center justify-between px-4 lg:px-6 border-b border-primary/10 dark:border-white/5 bg-white/60 dark:bg-gray-900/60 backdrop-blur-xl">
        <button @click="sidebarOpen = !sidebarOpen" class="lg:hidden p-2 rounded-lg hover:bg-primary/5">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" /></svg>
        </button>

        <div class="hidden lg:flex items-center gap-2 text-sm text-muted-foreground">
          <span class="font-display font-semibold text-foreground">肯の机</span>
          <span>·</span>
          <span>不将就</span>
        </div>

        <div class="flex items-center gap-2">
          <!-- Language toggle -->
          <button @click="toggleLocale" class="p-2 rounded-lg hover:bg-primary/5 dark:hover:bg-white/5 text-sm font-medium transition-colors">
            {{ currentLocale === 'zh-CN' ? 'EN' : '中' }}
          </button>

          <!-- Theme toggle -->
          <button @click="themeStore.toggle()" class="p-2 rounded-lg hover:bg-primary/5 dark:hover:bg-white/5 transition-colors">
            <svg v-if="themeStore.isDark" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" /></svg>
            <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z" /></svg>
          </button>

          <!-- User dropdown -->
          <div class="relative" ref="dropdownRef">
            <button @click="dropdownOpen = !dropdownOpen" class="flex items-center gap-2 p-1.5 pr-3 rounded-full hover:bg-primary/5 dark:hover:bg-white/5 transition-colors">
              <div class="w-8 h-8 rounded-full bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white text-sm font-bold">
                {{ userInitial }}
              </div>
              <span class="hidden sm:block text-sm font-medium truncate max-w-[120px]">{{ authStore.user?.email || 'User' }}</span>
              <svg class="w-4 h-4 text-muted-foreground" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" /></svg>
            </button>
            <div v-if="dropdownOpen" class="absolute right-0 mt-2 w-48 rounded-xl border border-primary/10 dark:border-white/8 bg-white dark:bg-gray-900 shadow-lg py-1 z-50">
              <router-link to="/profile" class="block px-4 py-2 text-sm hover:bg-primary/5 dark:hover:bg-white/5" @click="dropdownOpen = false">{{ t('components.menu.profile') }}</router-link>
              <hr class="my-1 border-primary/10 dark:border-white/5" />
              <button @click="handleLogout" class="w-full text-left px-4 py-2 text-sm text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20">{{ t('components.menu.logout') }}</button>
            </div>
          </div>
        </div>
      </header>

      <!-- Page content -->
      <main class="flex-1 overflow-y-auto p-4 lg:p-6">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useThemeStore } from '@/stores'
import { loadLanguage } from '@/i18n'

const { t, locale } = useI18n()
const router = useRouter()
const authStore = useAuthStore()
const themeStore = useThemeStore()

const sidebarOpen = ref(false)
const dropdownOpen = ref(false)
const dropdownRef = ref(null)
const currentLocale = ref(locale.value)

const userInitial = computed(() => {
  const email = authStore.user?.email || ''
  return email.charAt(0).toUpperCase() || 'U'
})

const toggleLocale = async () => {
  const next = currentLocale.value === 'en-US' ? 'zh-CN' : 'en-US'
  await loadLanguage(next)
  currentLocale.value = next
}

const handleLogout = () => {
  authStore.logout()
  dropdownOpen.value = false
  router.push('/auth/')
}

const handleClickOutside = (e) => {
  if (dropdownRef.value && !dropdownRef.value.contains(e.target)) {
    dropdownOpen.value = false
  }
}

onMounted(() => document.addEventListener('click', handleClickOutside))
onUnmounted(() => document.removeEventListener('click', handleClickOutside))
</script>

<style scoped>
.nav-item {
  @apply flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-medium text-gray-600 dark:text-gray-400 transition-all duration-200;
}
.nav-item:hover {
  background: oklch(0.64 0.16 11 / 0.05);
}
:is(.dark) .nav-item:hover {
  background: rgb(255 255 255 / 0.05);
}
.nav-item-active {
  background: oklch(0.64 0.16 11 / 0.1);
  color: oklch(0.64 0.16 11);
  @apply font-semibold;
}
:is(.dark) .nav-item-active {
  background: oklch(0.64 0.16 11 / 0.15);
  @apply text-rose-300;
}
.nav-group-title {
  @apply px-3 mb-1.5 text-xs font-semibold uppercase tracking-wider;
  color: oklch(0.55 0.02 10 / 0.6);
}
</style>
