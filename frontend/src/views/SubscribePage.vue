<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="rose-shell p-8 text-center">
      <div class="rose-grid"></div>
      <div class="relative z-10">
        <h1 class="text-2xl sm:text-3xl font-display font-bold mb-2">{{ t('subscribe.showcase.title') }}</h1>
        <p class="text-muted-foreground mb-4">{{ t('subscribe.showcase.subtitle') }}</p>
        <div class="flex items-center justify-center gap-6">
          <div class="text-center">
            <div class="text-2xl font-display font-bold rose-section-title">{{ plans.length }}</div>
            <div class="text-xs text-muted-foreground">{{ t('subscribe.showcase.metricPlans') }}</div>
          </div>
          <div class="w-px h-8 bg-primary/10 dark:bg-white/10"></div>
          <div class="text-center">
            <div class="text-2xl font-display font-bold rose-section-title">¥35</div>
            <div class="text-xs text-muted-foreground">{{ t('subscribe.showcase.metricStart') }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Plan cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
      <div v-for="(plan, i) in plans" :key="i" class="rose-shell p-6 flex flex-col hover:shadow-rose transition-all duration-300 hover:-translate-y-1">
        <div class="rose-grid"></div>
        <div class="relative z-10 flex-1 flex flex-col">
          <div class="text-xs font-mono text-muted-foreground mb-2">#{{ String(i + 1).padStart(2, '0') }}</div>
          <h3 class="font-display font-bold text-xl mb-1">{{ plan.name }}</h3>
          <p class="text-sm text-muted-foreground mb-4">{{ plan.desc }}</p>

          <div class="text-3xl font-display font-bold rose-section-title mb-4">
            ¥{{ plan.price }}<span class="text-sm font-normal text-muted-foreground">/{{ t('main.Month') }}</span>
          </div>

          <!-- Highlights -->
          <div class="mb-4">
            <div class="text-xs font-semibold uppercase tracking-wider text-muted-foreground/60 mb-2">{{ t('subscribe.showcase.highlights') }}</div>
            <ul class="space-y-1.5">
              <li v-for="h in plan.highlights" :key="h" class="flex items-center gap-2 text-sm">
                <svg class="w-4 h-4 text-primary flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" /></svg>
                {{ h }}
              </li>
            </ul>
          </div>

          <!-- Specs -->
          <div class="grid grid-cols-2 gap-2 mb-5 mt-auto">
            <div class="text-center p-2 rounded-lg bg-primary/5 dark:bg-white/5">
              <div class="text-xs text-muted-foreground">{{ t('subscribe.detail.connectedDevices') }}</div>
              <div class="text-sm font-semibold">{{ plan.devices }}</div>
            </div>
            <div class="text-center p-2 rounded-lg bg-primary/5 dark:bg-white/5">
              <div class="text-xs text-muted-foreground">{{ t('subscribe.detail.cycle') || '周期' }}</div>
              <div class="text-sm font-semibold">{{ plan.cycle === 'monthly' ? '月付' : plan.cycle === 'quarterly' ? '季付' : '年付' }}</div>
            </div>
          </div>

          <router-link :to="`/purchasing/?plan=${plan.id}`" class="block w-full text-center py-3 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose-light hover:shadow-rose transition-all duration-300">
            {{ t('subscribe.showcase.instantAccess') }}
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSubscribeStore } from '@/stores'
import { commonAPI } from '@/api'

const { t } = useI18n()
const subscribeStore = useSubscribeStore()

const defaultHighlights = {
  1: ['全球节点接入', '基础线路优化', '7×24 在线支持'],
  2: ['全球节点接入', '高级线路优化', '优先技术支持', '流媒体解锁'],
  3: ['全球节点接入', '专线线路优化', '优先技术支持', '流媒体解锁', 'ChatGPT 解锁'],
  4: ['全球节点接入', '专线线路优化', 'VIP 技术支持', '全平台解锁', '独享IP可选'],
  5: ['全球节点接入', '顶级线路优化', 'VIP 专属支持', '全平台解锁', '独享IP', '定制化服务'],
}

const plans = ref([])

onMounted(async () => {
  subscribeStore.loadPlans()
  try {
    const res = await commonAPI.getPlans()
    const raw = res.data || res || []
    plans.value = raw.map((p, i) => ({
      ...p,
      devices: p.device_limit > 0 ? String(p.device_limit) : 'No Limit',
      highlights: defaultHighlights[i + 1] || ['全球节点接入', '基础线路优化'],
    }))
  } catch (e) { /* empty */ }
})
</script>
