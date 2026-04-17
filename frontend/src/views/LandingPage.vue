<template>
  <div class="min-h-screen">
    <!-- Navbar -->
    <nav class="fixed top-0 inset-x-0 z-50 px-4 py-3">
      <div class="max-w-6xl mx-auto">
        <div class="rose-nav-shell flex items-center justify-between px-5 py-3">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold text-lg shadow-rose">肯</div>
            <span class="font-display font-bold text-lg">肯の机</span>
          </div>
          <div class="flex items-center gap-3">
            <button @click="toggleLocale" class="px-3 py-1.5 rounded-lg text-sm font-medium hover:bg-primary/5 transition-colors">
              {{ currentLocale === 'zh-CN' ? 'EN' : '中' }}
            </button>
            <button @click="themeStore.toggle()" class="p-2 rounded-lg hover:bg-primary/5 transition-colors">
              <svg v-if="themeStore.isDark" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" /></svg>
              <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z" /></svg>
            </button>
            <router-link to="/auth/" class="px-4 py-2 rounded-full bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300 hover:scale-105">
              {{ t('components.loginRegister') }}
            </router-link>
          </div>
        </div>
      </div>
    </nav>

    <!-- Hero Section -->
    <section class="relative pt-32 pb-20 overflow-hidden">
      <div class="rose-mist">
        <div class="rose-mist__layer rose-mist__layer--primary"></div>
        <div class="rose-mist__layer rose-mist__layer--secondary"></div>
      </div>
      <div class="max-w-6xl mx-auto px-4 text-center relative z-10">
        <div class="flex items-center justify-center gap-2 mb-6">
          <span class="rose-pill text-xs">{{ t('main.hero_tag_speed') }}</span>
          <span class="rose-pill text-xs">{{ t('main.hero_tag_design') }}</span>
          <span class="rose-pill text-xs">{{ t('main.hero_tag_motion') }}</span>
        </div>
        <h1 class="text-4xl sm:text-5xl lg:text-6xl font-display font-bold mb-4">
          {{ t('main.welcome') }}
          <span class="rose-section-title"> 肯の机</span>
        </h1>
        <p class="text-lg text-muted-foreground mb-8 max-w-xl mx-auto">肯の机，不将就</p>
        <div class="flex items-center justify-center gap-4">
          <router-link to="/auth/" class="px-6 py-3 rounded-full bg-gradient-to-r from-primary to-rose-500 text-white font-semibold shadow-rose hover:shadow-rose-dark transition-all duration-300 hover:scale-105">
            {{ t('main.started') }}
          </router-link>
          <a href="#pricing" class="px-6 py-3 rounded-full border border-primary/20 dark:border-white/10 font-semibold hover:bg-primary/5 transition-all duration-300">
            {{ t('main.product_showcase_title') }}
          </a>
        </div>
      </div>
    </section>

    <!-- Features / Stats Section -->
    <section class="py-16">
      <div class="max-w-6xl mx-auto px-4">
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div class="rose-panel p-6 text-center">
            <div class="text-3xl font-display font-bold rose-section-title mb-1">10K+</div>
            <div class="font-semibold mb-1">{{ t('main.users') }}</div>
            <div class="text-sm text-muted-foreground">{{ t('main.users_description') }}</div>
          </div>
          <div class="rose-panel p-6 text-center">
            <div class="text-3xl font-display font-bold rose-section-title mb-1">200+</div>
            <div class="font-semibold mb-1">{{ t('main.servers') }}</div>
            <div class="text-sm text-muted-foreground">{{ t('main.servers_description') }}</div>
          </div>
          <div class="rose-panel p-6 text-center">
            <div class="text-3xl font-display font-bold rose-section-title mb-1">50+</div>
            <div class="font-semibold mb-1">{{ t('main.locations') }}</div>
            <div class="text-sm text-muted-foreground">{{ t('main.locations_description') }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Pricing Section -->
    <section id="pricing" class="py-16">
      <div class="max-w-6xl mx-auto px-4">
        <div class="text-center mb-12">
          <h2 class="text-3xl font-display font-bold mb-3">{{ t('main.product_showcase_title') }}</h2>
          <p class="text-muted-foreground">{{ t('main.product_showcase_description') }}</p>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-5">
          <div v-for="(plan, i) in plans" :key="i" class="rose-shell p-5 flex flex-col hover:shadow-rose transition-all duration-300 hover:-translate-y-1">
            <div class="rose-grid"></div>
            <div class="relative z-10">
              <div class="text-xs font-mono text-muted-foreground mb-2">#{{ String(i + 1).padStart(2, '0') }}</div>
              <h3 class="font-display font-bold text-lg mb-1">{{ plan.name }}</h3>
              <p class="text-sm text-muted-foreground mb-3">{{ plan.desc }}</p>
              <div class="text-2xl font-display font-bold rose-section-title mb-4">¥{{ plan.price }}<span class="text-sm font-normal text-muted-foreground">/月</span></div>
              <router-link to="/auth/" class="block w-full text-center py-2.5 rounded-xl bg-gradient-to-r from-primary to-rose-500 text-white text-sm font-semibold shadow-rose-light hover:shadow-rose transition-all duration-300">
                {{ t('main.started') }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Network Section -->
    <section class="py-16">
      <div class="max-w-6xl mx-auto px-4">
        <div class="rose-shell p-8 lg:p-12">
          <div class="rose-grid"></div>
          <div class="relative z-10 text-center mb-10">
            <span class="rose-pill text-xs mb-4 inline-block">{{ t('main.global_map_badge') }}</span>
            <h2 class="text-3xl font-display font-bold mb-3">{{ t('main.global_map_itle') }}</h2>
            <p class="text-muted-foreground max-w-lg mx-auto">{{ t('main.global_map_description') }}</p>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div class="rose-panel p-5 text-center">
              <div class="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center mx-auto mb-3">
                <svg class="w-5 h-5 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M13 10V3L4 14h7v7l9-11h-7z" /></svg>
              </div>
              <h3 class="font-semibold mb-1">{{ t('main.global_map_pillar_network_title') }}</h3>
              <p class="text-sm text-muted-foreground">{{ t('main.global_map_pillar_network_desc') }}</p>
            </div>
            <div class="rose-panel p-5 text-center">
              <div class="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center mx-auto mb-3">
                <svg class="w-5 h-5 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
              </div>
              <h3 class="font-semibold mb-1">{{ t('main.global_map_pillar_coverage_title') }}</h3>
              <p class="text-sm text-muted-foreground">{{ t('main.global_map_pillar_coverage_desc') }}</p>
            </div>
            <div class="rose-panel p-5 text-center">
              <div class="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center mx-auto mb-3">
                <svg class="w-5 h-5 text-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" /></svg>
              </div>
              <h3 class="font-semibold mb-1">{{ t('main.global_map_pillar_experience_title') }}</h3>
              <p class="text-sm text-muted-foreground">{{ t('main.global_map_pillar_experience_desc') }}</p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Footer -->
    <SiteFooter />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useThemeStore } from '@/stores'
import { loadLanguage } from '@/i18n'
import SiteFooter from '@/components/SiteFooter.vue'

const { t, locale } = useI18n()
const themeStore = useThemeStore()
const currentLocale = ref(locale.value)

const toggleLocale = async () => {
  const next = currentLocale.value === 'en-US' ? 'zh-CN' : 'en-US'
  await loadLanguage(next)
  currentLocale.value = next
}

const plans = [
  { name: '奶酪棒', desc: '轻量入门', price: 35 },
  { name: '两根奶酪棒', desc: '日常使用', price: 70 },
  { name: '三根奶酪棒', desc: '进阶体验', price: 105 },
  { name: '全家桶', desc: '家庭共享', price: 150 },
  { name: '畅选桶', desc: '极致畅享', price: 300 },
]
</script>
