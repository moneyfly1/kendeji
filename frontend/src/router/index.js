import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Landing',
    component: () => import('@/views/LandingPage.vue'),
    meta: { guest: true }
  },
  // ========== 管理员路由 ==========
  {
    path: '/admin/dashboard',
    name: 'AdminDashboard',
    component: () => import('@/views/admin/AdminDashboard.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/users',
    name: 'AdminUsers',
    component: () => import('@/views/admin/AdminUsers.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/plans',
    name: 'AdminPlans',
    component: () => import('@/views/admin/AdminPlans.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/servers',
    name: 'AdminServers',
    component: () => import('@/views/admin/AdminServers.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/orders',
    name: 'AdminOrders',
    component: () => import('@/views/admin/AdminOrders.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/announcements',
    name: 'AdminAnnouncements',
    component: () => import('@/views/admin/AdminAnnouncements.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/documents',
    name: 'AdminDocuments',
    component: () => import('@/views/admin/AdminDocuments.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/tickets',
    name: 'AdminTickets',
    component: () => import('@/views/admin/AdminTickets.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/config',
    name: 'AdminConfig',
    component: () => import('@/views/admin/AdminConfig.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/coupons',
    name: 'AdminCoupons',
    component: () => import('@/views/admin/AdminCoupons.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/payment-configs',
    name: 'AdminPaymentConfigs',
    component: () => import('@/views/admin/AdminPaymentConfigs.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/subscriptions',
    name: 'AdminSubscriptions',
    component: () => import('@/views/admin/AdminSubscriptions.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/node-collect',
    name: 'AdminNodeCollect',
    component: () => import('@/views/admin/AdminNodeCollect.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/dedicated-nodes',
    name: 'AdminDedicatedNodes',
    component: () => import('@/views/admin/AdminDedicatedNodes.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/knowledge',
    name: 'AdminKnowledge',
    component: () => import('@/views/admin/AdminKnowledge.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },
  {
    path: '/admin/email-queue',
    name: 'AdminEmailQueue',
    component: () => import('@/views/admin/AdminEmailQueue.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, layout: 'admin' }
  },


  {
    path: '/auth/',
    name: 'Auth',
    component: () => import('@/views/AuthPage.vue'),
    meta: { guest: true }
  },
  {
    path: '/tos',
    name: 'Tos',
    component: () => import('@/views/TosPage.vue'),
    meta: { guest: true }
  },
  {
    path: '/privacy-policy',
    name: 'PrivacyPolicy',
    component: () => import('@/views/PrivacyPolicyPage.vue'),
    meta: { guest: true }
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/DashboardPage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/subscribe',
    name: 'Subscribe',
    component: () => import('@/views/SubscribePage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('@/views/ProfilePage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/order',
    name: 'Order',
    component: () => import('@/views/OrderPage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/wallet',
    name: 'Wallet',
    component: () => import('@/views/WalletPage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/affiliate',
    name: 'Affiliate',
    component: () => import('@/views/AffiliatePage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/document',
    name: 'Document',
    component: () => import('@/views/DocumentPage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/announcement',
    name: 'Announcement',
    component: () => import('@/views/AnnouncementPage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/ticket',
    name: 'Ticket',
    component: () => import('@/views/TicketPage.vue'),
    meta: { requiresAuth: true, layout: 'app' }
  },
  {
    path: '/purchasing/',
    name: 'Purchasing',
    component: () => import('@/views/PurchasingPage.vue'),
    meta: { layout: 'app' }
  },
  {
    path: '/purchasing/order/',
    name: 'PurchasingOrder',
    component: () => import('@/views/PurchasingOrderPage.vue'),
    meta: { layout: 'app' }
  },
  {
    path: '/payment',
    name: 'Payment',
    component: () => import('@/views/PaymentPage.vue'),
    meta: { layout: 'app' }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  }
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  const user = JSON.parse(localStorage.getItem('user') || '{}')
  if (to.meta.requiresAuth && !token) {
    next('/auth/')
  } else if (to.meta.requiresAdmin && !user.is_admin) {
    next('/dashboard')
  } else if (to.meta.guest && token && to.name !== 'Tos' && to.name !== 'PrivacyPolicy') {
    if (to.name === 'Landing') {
      next('/dashboard')
    } else {
      next()
    }
  } else {
    next()
  }
})

export default router
