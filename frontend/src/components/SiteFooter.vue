<template>
  <footer class="border-t border-primary/10 dark:border-white/5 bg-white/40 dark:bg-gray-950/40 backdrop-blur-sm">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div class="flex flex-col md:flex-row items-center justify-between gap-4">
        <div class="flex items-center gap-3">
          <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-primary to-rose-400 flex items-center justify-center text-white font-bold text-sm shadow-rose">肯</div>
          <div>
            <span class="font-display font-bold">肯の机</span>
            <span class="text-muted-foreground text-sm ml-2">不将就</span>
          </div>
        </div>
        <div class="flex items-center gap-4 text-sm text-muted-foreground">
          <router-link to="/tos" class="hover:text-primary transition-colors">{{ t('components.footer.tos') }}</router-link>
          <span>·</span>
          <router-link to="/privacy-policy" class="hover:text-primary transition-colors">{{ t('components.footer.privacyPolicy') }}</router-link>
        </div>
        <div class="text-sm text-muted-foreground">
          © {{ new Date().getFullYear() }} 肯の机. {{ t('components.footer.copyright') }}.
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
</script>
