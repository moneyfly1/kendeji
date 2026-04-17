<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('components.menu.announcement') }}</h1>

    <div v-if="announcements.length" class="space-y-4">
      <div v-for="a in announcements" :key="a.id" class="rose-shell p-5 hover:shadow-rose-light transition-all duration-200 cursor-pointer" @click="selected = a">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="flex items-start justify-between">
            <div>
              <h3 class="font-semibold mb-1">{{ a.title }}</h3>
              <p class="text-sm text-muted-foreground line-clamp-2">{{ a.summary }}</p>
            </div>
            <span class="text-xs text-muted-foreground whitespace-nowrap ml-4">{{ a.created_at }}</span>
          </div>
        </div>
      </div>
    </div>
    <EmptyState v-else />

    <!-- Detail Modal -->
    <div v-if="selected" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4" @click.self="selected = null">
      <div class="rose-shell p-6 w-full max-w-2xl max-h-[80vh] overflow-y-auto">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="flex items-start justify-between mb-4">
            <h2 class="font-display font-bold text-xl">{{ selected.title }}</h2>
            <button @click="selected = null" class="p-1 rounded-lg hover:bg-primary/5 transition-colors">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
          </div>
          <div class="text-xs text-muted-foreground mb-4">{{ selected.created_at }}</div>
          <div class="prose prose-sm dark:prose-invert max-w-none" v-html="renderMd(selected.content)"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import EmptyState from '@/components/EmptyState.vue'
import { announcementAPI } from '@/api'

const { t } = useI18n()
const selected = ref(null)
const announcements = ref([])

const renderMd = (content) => {
  try { return marked(content || '') } catch { return content }
}

onMounted(async () => {
  try {
    const res = await announcementAPI.getList()
    announcements.value = res.data || res || []
  } catch (e) { /* empty */ }
})
</script>
