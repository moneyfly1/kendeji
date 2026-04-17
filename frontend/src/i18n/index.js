import { createI18n } from 'vue-i18n'

const loadLocaleMessages = async (locale) => {
  const modules = [
    'main', 'auth', 'components', 'dashboard', 'document',
    'layout', 'order', 'payment', 'profile', 'subscribe',
    'ticket', 'wallet'
  ]
  const messages = {}
  for (const mod of modules) {
    try {
      const res = await fetch(`/assets/locales/${locale}/${mod}.json`)
      if (res.ok) {
        const json = await res.json()
        Object.assign(messages, { [mod]: json })
      }
    } catch (e) {
      console.warn(`Failed to load ${locale}/${mod}.json`)
    }
  }
  return messages
}

const savedLocale = localStorage.getItem('locale') || 'en-US'

const i18n = createI18n({
  legacy: false,
  locale: savedLocale,
  fallbackLocale: 'en-US',
  messages: {}
})

export const loadLanguage = async (locale) => {
  const messages = await loadLocaleMessages(locale)
  i18n.global.setLocaleMessage(locale, messages)
  i18n.global.locale.value = locale
  localStorage.setItem('locale', locale)
  document.documentElement.lang = locale
}

// Init load
loadLanguage(savedLocale)

export default i18n
