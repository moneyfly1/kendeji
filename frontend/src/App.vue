<template>
  <div id="app" class="min-h-screen bg-gradient-to-b from-rose-50/50 to-white dark:from-gray-950 dark:to-gray-900 text-foreground transition-colors duration-300">
    <AdminLayout v-if="route.meta.layout === 'admin'" />
    <AppLayout v-else-if="route.meta.layout === 'app'" />
    <router-view v-else />
  </div>
</template>

<script setup>
import { useRoute } from 'vue-router'
import { useThemeStore } from '@/stores'
import AppLayout from '@/layouts/AppLayout.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'

const route = useRoute()
const themeStore = useThemeStore()
themeStore.applyTheme()
</script>
