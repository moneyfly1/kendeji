<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('components.menu.document') }}</h1>

    <!-- Tags -->
    <div class="flex flex-wrap gap-2">
      <button v-for="tag in tags" :key="tag" @click="activeTag = tag" :class="['px-4 py-2 rounded-xl text-sm font-medium transition-all', activeTag === tag ? 'bg-primary text-white shadow-rose-light' : 'bg-primary/5 dark:bg-white/5 hover:bg-primary/10 dark:hover:bg-white/10']">
        {{ tag }}
      </button>
    </div>

    <!-- Document cards -->
    <div v-if="filteredDocs.length" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div v-for="doc in filteredDocs" :key="doc.id" @click="openDoc(doc)" class="rose-shell p-5 hover:shadow-rose transition-all duration-300 hover:-translate-y-0.5 cursor-pointer">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <div class="flex items-start gap-3 mb-3">
            <div class="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center flex-shrink-0">
              <svg class="w-5 h-5 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>
            </div>
            <div class="flex-1 min-w-0">
              <h3 class="font-semibold text-sm truncate">{{ doc.title }}</h3>
              <div class="text-xs text-muted-foreground mt-0.5">{{ formatDate(doc.updated_at) }}</div>
            </div>
          </div>
          <div class="flex items-center justify-between">
            <span class="px-2 py-0.5 rounded-full bg-primary/5 dark:bg-white/5 text-xs text-muted-foreground">{{ doc.category }}</span>
            <span class="text-sm text-primary font-medium">{{ t('document.read') }} →</span>
          </div>
        </div>
      </div>
    </div>
    <EmptyState v-else />

    <!-- Document Detail Modal -->
    <div v-if="showDetail" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4" @click.self="showDetail = false">
      <div class="rose-shell p-0 w-full max-w-2xl max-h-[85vh] flex flex-col">
        <div class="rose-grid"></div>
        <div class="relative z-10 flex flex-col h-full">
          <!-- Header -->
          <div class="flex items-start justify-between p-5 pb-3 border-b border-primary/8 dark:border-white/8">
            <div class="flex-1 min-w-0 pr-4">
              <h2 class="font-display font-bold text-lg leading-snug">{{ currentDoc?.title }}</h2>
              <div class="flex items-center gap-3 mt-2">
                <span class="px-2 py-0.5 rounded-full bg-primary/5 dark:bg-white/5 text-xs text-muted-foreground">{{ currentDoc?.category }}</span>
                <span class="text-xs text-muted-foreground">{{ formatDate(currentDoc?.updated_at) }}</span>
              </div>
            </div>
            <button @click="showDetail = false" class="p-1.5 rounded-lg hover:bg-primary/5 transition-colors flex-shrink-0">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
          </div>
          <!-- Body -->
          <div class="flex-1 overflow-y-auto p-5">
            <div v-if="detailLoading" class="flex items-center justify-center py-12">
              <div class="w-6 h-6 border-2 border-primary/30 border-t-primary rounded-full animate-spin"></div>
            </div>
            <div v-else class="prose prose-sm dark:prose-invert max-w-none doc-content" v-html="currentDoc?.content || '暂无内容'"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import EmptyState from '@/components/EmptyState.vue'
import { documentAPI } from '@/api'

const { t } = useI18n()

const activeTag = ref(t('document.all'))
const tags = ref([t('document.all')])
const documents = ref([])
const showDetail = ref(false)
const currentDoc = ref(null)
const detailLoading = ref(false)

const filteredDocs = computed(() => {
  if (activeTag.value === t('document.all')) return documents.value
  return documents.value.filter(d => d.category === activeTag.value)
})

const formatDate = (d) => {
  if (!d) return ''
  return d.length > 10 ? d.slice(0, 10) : d
}

const openDoc = async (doc) => {
  showDetail.value = true
  currentDoc.value = { ...doc }
  detailLoading.value = true
  try {
    const res = await documentAPI.getDetail(doc.id)
    currentDoc.value = res.data || res
  } catch (e) {
    currentDoc.value = { ...doc, content: '加载失败，请稍后重试' }
  } finally {
    detailLoading.value = false
  }
}

onMounted(async () => {
  try {
    const res = await documentAPI.getList()
    documents.value = res.data || res || []
    const cats = [...new Set(documents.value.map(d => d.category).filter(Boolean))]
    tags.value = [t('document.all'), ...cats]
  } catch (e) { /* empty */ }
})
</script>

<style scoped>
.doc-content :deep(h1),
.doc-content :deep(h2),
.doc-content :deep(h3) {
  margin-top: 1.2em;
  margin-bottom: 0.5em;
  font-weight: 600;
}
.doc-content :deep(p) {
  margin-bottom: 0.8em;
  line-height: 1.7;
}
.doc-content :deep(a) {
  color: oklch(0.64 0.16 11);
  text-decoration: underline;
}
.doc-content :deep(code) {
  padding: 0.15em 0.4em;
  border-radius: 0.375rem;
  font-size: 0.85em;
  background: oklch(0.64 0.16 11 / 0.08);
}
.doc-content :deep(pre) {
  padding: 1em;
  border-radius: 0.75rem;
  overflow-x: auto;
  background: oklch(0.15 0 0);
  color: #e5e5e5;
}
.doc-content :deep(img) {
  max-width: 100%;
  border-radius: 0.75rem;
}
.doc-content :deep(ul),
.doc-content :deep(ol) {
  padding-left: 1.5em;
  margin-bottom: 0.8em;
}
</style>
