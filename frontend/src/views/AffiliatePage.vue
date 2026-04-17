<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-display font-bold">{{ t('components.menu.affiliate') }}</h1>

    <!-- Commission Overview -->
    <div class="rose-shell p-6">
      <div class="rose-grid"></div>
      <div class="relative z-10 text-center">
        <div class="text-xs text-muted-foreground mb-1">Total Commission</div>
        <div class="text-4xl font-display font-bold rose-section-title mb-2">¥{{ totalCommission }}</div>
        <div class="text-sm text-muted-foreground">Commission Rate: <span class="text-primary font-semibold">5%</span></div>
      </div>
    </div>

    <!-- Invite Code -->
    <div class="rose-shell p-5">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <h3 class="font-semibold mb-3">{{ t('layout.inviteCode') }}</h3>
        <div class="flex gap-3">
          <div class="flex-1 p-3 rounded-xl bg-primary/5 dark:bg-white/5 font-mono text-sm select-all">{{ inviteCode }}</div>
          <button @click="copyLink" class="px-5 py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light hover:shadow-rose transition-all duration-300 whitespace-nowrap">
            Copy Invite Link
          </button>
        </div>
      </div>
    </div>

    <!-- Invite Records -->
    <div class="rose-shell overflow-hidden">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <div class="px-5 py-3 border-b border-primary/10 dark:border-white/5">
          <h3 class="font-semibold">Invite Records</h3>
        </div>
        <div v-if="records.length" class="divide-y divide-primary/5 dark:divide-white/3">
          <div v-for="r in records" :key="r.id" class="flex items-center justify-between px-5 py-3 hover:bg-primary/3 dark:hover:bg-white/3 transition-colors">
            <div>
              <div class="text-sm font-medium">{{ r.email }}</div>
              <div class="text-xs text-muted-foreground">{{ r.created_at }}</div>
            </div>
            <div class="text-sm font-semibold text-green-600">+¥{{ (r.commission / 100).toFixed(2) }}</div>
          </div>
        </div>
        <EmptyState v-else />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores'
import { userAPI } from '@/api'
import EmptyState from '@/components/EmptyState.vue'

const { t } = useI18n()
const authStore = useAuthStore()

const records = ref([])
const affiliateCount = ref({})

const inviteCode = computed(() => authStore.user?.invite_code || 'N/A')
const totalCommission = computed(() => ((affiliateCount.value?.commission || 0) / 100).toFixed(2))

const copyLink = () => {
  const link = `${window.location.origin}/#/auth/?code=${inviteCode.value}`
  navigator.clipboard.writeText(link).then(() => alert(t('layout.copySuccess')))
}

onMounted(async () => {
  try {
    const countRes = await userAPI.getAffiliateInfo()
    affiliateCount.value = countRes.data || countRes || {}
    const listRes = await userAPI.getAffiliateRecords()
    records.value = listRes.data || listRes || []
  } catch (e) { /* empty */ }
})
</script>
