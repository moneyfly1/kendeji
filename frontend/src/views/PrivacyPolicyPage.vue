<template>
  <div class="min-h-screen">
    <nav class="fixed top-0 inset-x-0 z-50 px-4 py-3">
      <div class="max-w-4xl mx-auto">
        <div class="rose-nav-shell flex items-center justify-between px-5 py-3">
          <router-link to="/" class="flex items-center gap-3">
            <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold shadow-rose">肯</div>
            <span class="font-display font-bold">肯の机</span>
          </router-link>
          <router-link to="/" class="text-sm text-primary font-medium hover:underline">← Back</router-link>
        </div>
      </div>
    </nav>
    <div class="max-w-4xl mx-auto px-4 pt-24 pb-16">
      <div class="rose-shell p-8">
        <div class="rose-grid"></div>
        <div class="relative z-10">
          <h1 class="text-3xl font-display font-bold mb-6">{{ t('auth.privacyPolicy') }}</h1>
          <div v-if="loading" class="text-center py-10 text-muted-foreground">Loading...</div>
          <div v-else class="prose prose-sm dark:prose-invert max-w-none" v-html="content"></div>
        </div>
      </div>
    </div>
    <SiteFooter />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import { commonAPI } from '@/api'
import SiteFooter from '@/components/SiteFooter.vue'

const { t } = useI18n()
const loading = ref(true)
const content = ref('')

onMounted(async () => {
  try {
    const res = await commonAPI.getPrivacy()
    content.value = marked(res.data?.content || res.content || 'Privacy Policy content will be displayed here.')
  } catch {
    content.value = '<p>Privacy Policy content will be displayed here.</p>'
  } finally {
    loading.value = false
  }
})
</script>
