import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authAPI, userAPI, commonAPI, planAPI, orderAPI, ticketAPI, announcementAPI, documentAPI } from '@/api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref(JSON.parse(localStorage.getItem('user') || 'null'))
  const isAuthenticated = computed(() => !!token.value)

  const login = async (data) => {
    const res = await authAPI.login(data)
    if (res.data?.token) {
      token.value = res.data.token
      user.value = res.data.user || null
      localStorage.setItem('token', res.data.token)
      if (res.data.user) localStorage.setItem('user', JSON.stringify(res.data.user))
    }
    return res
  }

  const register = async (data) => {
    const res = await authAPI.register(data)
    if (res.data?.token) {
      token.value = res.data.token
      user.value = res.data.user || null
      localStorage.setItem('token', res.data.token)
      if (res.data.user) localStorage.setItem('user', JSON.stringify(res.data.user))
    }
    return res
  }

  const fetchUser = async () => {
    try {
      const res = await userAPI.getInfo()
      user.value = res.data || res
      localStorage.setItem('user', JSON.stringify(user.value))
    } catch (e) {
      console.error('Failed to fetch user info', e)
    }
  }

  const logout = () => {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return { token, user, isAuthenticated, login, register, fetchUser, logout }
})

export const useSiteStore = defineStore('site', () => {
  const config = ref({})
  const loading = ref(false)

  const loadConfig = async () => {
    loading.value = true
    try {
      const res = await commonAPI.getSiteConfig()
      config.value = res.data || res
    } catch (e) {
      console.error('Failed to load site config', e)
    } finally {
      loading.value = false
    }
  }

  return { config, loading, loadConfig }
})

export const useSubscribeStore = defineStore('subscribe', () => {
  const subscription = ref(null)
  const plans = ref([])
  const servers = ref([])
  const loading = ref(false)

  const loadSubscription = async () => {
    loading.value = true
    try {
      const res = await userAPI.getSubscribe()
      subscription.value = res.data || res
    } catch (e) { /* empty */ } finally { loading.value = false }
  }

  const loadPlans = async () => {
    try {
      const res = await planAPI.getList()
      plans.value = res.data || res || []
    } catch (e) { /* empty */ }
  }

  const loadServers = async () => {
    try {
      const res = await orderAPI.getServers()
      servers.value = res.data?.servers || res.servers || []
    } catch (e) { /* empty */ }
  }

  return { subscription, plans, servers, loading, loadSubscription, loadPlans, loadServers }
})

export const useOrderStore = defineStore('order', () => {
  const orders = ref([])
  const loading = ref(false)

  const loadOrders = async () => {
    loading.value = true
    try {
      const res = await orderAPI.getList()
      orders.value = res.data || res || []
    } catch (e) { /* empty */ } finally { loading.value = false }
  }

  const buyPlan = async (data) => {
    return await orderAPI.buy(data)
  }

  return { orders, loading, loadOrders, buyPlan }
})

export const useTicketStore = defineStore('ticket', () => {
  const tickets = ref([])
  const loading = ref(false)

  const loadTickets = async () => {
    loading.value = true
    try {
      const res = await ticketAPI.getList()
      tickets.value = res.data || res || []
    } catch (e) { /* empty */ } finally { loading.value = false }
  }

  const createTicket = async (data) => {
    return await ticketAPI.create(data)
  }

  return { tickets, loading, loadTickets, createTicket }
})

export const useThemeStore = defineStore('theme', () => {
  const isDark = ref(localStorage.getItem('theme') === 'dark')

  const toggle = () => {
    isDark.value = !isDark.value
    localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
    applyTheme()
  }

  const applyTheme = () => {
    if (isDark.value) {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.remove('dark')
    }
  }

  applyTheme()

  return { isDark, toggle, applyTheme }
})
