import axios from 'axios'

const api = axios.create({
  baseURL: '/v1',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' }
})

api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
}, error => Promise.reject(error))

api.interceptors.response.use(
  response => response.data,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.hash = '/auth/'
    }
    return Promise.reject(error)
  }
)

// 认证
export const authAPI = {
  login: (data) => api.post('/auth/login', data),
  register: (data) => api.post('/auth/register', data),
  sendCode: (data) => api.post('/auth/send-code', data),
  forgotPassword: (data) => api.post('/auth/forgot-password', data),
}

// 公共接口（无需认证）
export const commonAPI = {
  getSiteConfig: () => api.get('/common/config'),
  getPlans: () => api.get('/common/plans'),
  getAnnouncements: () => api.get('/common/announcements'),
  getDocuments: (params) => api.get('/common/documents', { params }),
  getDocument: (id) => api.get(`/common/document/${id}`),
  getTos: () => api.get('/common/tos'),
  getPrivacy: () => api.get('/common/privacy'),
  sendCode: (data) => api.post('/auth/send-code', data),
  getPaymentMethods: () => api.get('/common/payment-methods'),
}

// 用户接口（需认证）
export const userAPI = {
  getInfo: () => api.get('/user/info'),
  updateInfo: (data) => api.put('/user/info', data),
  changePassword: (data) => api.post('/user/change-password', data),
  logout: () => api.post('/user/logout'),
  // 订阅
  getSubscribe: () => api.get('/user/subscribe'),
  getSubscribeURL: () => api.get('/user/subscribe/url'),
  resetSubscribeToken: () => api.post('/user/subscribe/reset-token'),
  // 服务器
  getServers: () => api.get('/user/server'),
  // 钱包
  getWallet: () => api.get('/user/wallet'),
  rechargeWallet: (data) => api.post('/user/wallet/recharge', data),
  withdrawCommission: (data) => api.post('/user/wallet/withdraw', data),
  getBalanceLog: (params) => api.get('/user/wallet/logs', { params }),
  // 推介
  getAffiliateInfo: () => api.get('/user/affiliate'),
  getAffiliateRecords: (params) => api.get('/user/affiliate/records', { params }),
  // 通知设置
  updateNotify: (data) => api.post('/user/notify-settings', data),
}

// 套餐
export const planAPI = {
  getList: () => api.get('/common/plans'),
}

// 订单
export const orderAPI = {
  buy: (data) => api.post('/user/buy', data),
  getList: (params) => api.get('/user/orders', { params }),
  getDetail: (id) => api.get(`/user/order/${id}`),
  getServers: () => api.get('/user/server'),
}

// 工单
export const ticketAPI = {
  getList: (params) => api.get('/user/tickets', { params }),
  create: (data) => api.post('/user/ticket', data),
  getDetail: (id) => api.get(`/user/ticket/${id}`),
  sendMessage: (id, data) => api.post(`/user/ticket/${id}/message`, data),
  close: (id) => api.post(`/user/ticket/${id}/close`),
}

// 公告
export const announcementAPI = {
  getList: () => api.get('/common/announcements'),
}

// 文档
export const documentAPI = {
  getList: (params) => api.get('/common/documents', { params }),
  getDetail: (id) => api.get(`/common/document/${id}`),
}

// 管理员接口
export const adminAPI = {
  // 仪表盘
  getDashboard: () => api.get('/admin/dashboard'),
  // 用户管理
  getUsers: (params) => api.get('/admin/users', { params }),
  getUser: (id) => api.get(`/admin/user/${id}`),
  updateUser: (id, data) => api.put(`/admin/user/${id}`, data),
  deleteUser: (id) => api.delete(`/admin/user/${id}`),
  // 套餐管理
  getPlans: () => api.get('/admin/plans'),
  createPlan: (data) => api.post('/admin/plan', data),
  updatePlan: (id, data) => api.put(`/admin/plan/${id}`, data),
  deletePlan: (id) => api.delete(`/admin/plan/${id}`),
  // 服务器管理
  getServers: () => api.get('/admin/servers'),
  createServer: (data) => api.post('/admin/server', data),
  updateServer: (id, data) => api.put(`/admin/server/${id}`, data),
  deleteServer: (id) => api.delete(`/admin/server/${id}`),
  // 订单管理
  getOrders: (params) => api.get('/admin/orders', { params }),
  updateOrder: (id, data) => api.put(`/admin/order/${id}`, data),
  // 公告管理
  getAnnouncements: () => api.get('/admin/announcements'),
  createAnnouncement: (data) => api.post('/admin/announcement', data),
  updateAnnouncement: (id, data) => api.put(`/admin/announcement/${id}`, data),
  deleteAnnouncement: (id) => api.delete(`/admin/announcement/${id}`),
  // 文档管理
  getDocuments: () => api.get('/admin/documents'),
  createDocument: (data) => api.post('/admin/document', data),
  updateDocument: (id, data) => api.put(`/admin/document/${id}`, data),
  deleteDocument: (id) => api.delete(`/admin/document/${id}`),
  // 工单管理
  getTickets: (params) => api.get('/admin/tickets', { params }),
  getTicketDetail: (id) => api.get(`/admin/ticket/${id}`),
  replyTicket: (id, data) => api.post(`/admin/ticket/${id}/reply`, data),
  closeTicket: (id) => api.post(`/admin/ticket/${id}/close`),
  // 系统配置
  getConfig: () => api.get('/admin/config'),
  updateConfig: (data) => api.put('/admin/config', data),
  // 优惠券管理
  getCoupons: () => api.get('/admin/coupons'),
  createCoupon: (data) => api.post('/admin/coupon', data),
  updateCoupon: (id, data) => api.put(`/admin/coupon/${id}`, data),
  deleteCoupon: (id) => api.delete(`/admin/coupon/${id}`),
  // 支付配置管理
  getPaymentConfigs: () => api.get('/admin/payment-configs'),
  createPaymentConfig: (data) => api.post('/admin/payment-config', data),
  updatePaymentConfig: (id, data) => api.put(`/admin/payment-config/${id}`, data),
  deletePaymentConfig: (id) => api.delete(`/admin/payment-config/${id}`),
  // 订阅管理
  getSubscriptions: (params) => api.get('/admin/subscriptions', { params }),
  createSubscription: (data) => api.post('/admin/subscription', data),
  updateSubscription: (id, data) => api.put(`/admin/subscription/${id}`, data),
  deleteSubscription: (id) => api.delete(`/admin/subscription/${id}`),
  extendSubscription: (id, data) => api.post(`/admin/subscription/${id}/extend`, data),
  resetSubscription: (id) => api.post(`/admin/subscription/${id}/reset`),
  sendSubscriptionEmail: (id) => api.post(`/admin/subscription/${id}/send-email`),
  clearDevices: (id) => api.post(`/admin/subscription/${id}/clear-devices`),
  setDeviceLimit: (id, data) => api.post(`/admin/subscription/${id}/device-limit`, data),
  disableUser: (id) => api.post(`/admin/user/${id}/disable`),
  enableUser: (id) => api.post(`/admin/user/${id}/enable`),
  impersonateUser: (id) => api.post(`/admin/user/${id}/impersonate`),
  // 节点采集
  collectNodes: (data) => api.post('/admin/nodes/collect', data),
  importNodes: (data) => api.post('/admin/nodes/import', data),
  autoCollectNodes: () => api.post('/admin/nodes/auto-collect'),
  getCollectConfig: () => api.get('/admin/nodes/collect-config'),
  updateCollectConfig: (data) => api.put('/admin/nodes/collect-config', data),
  // 专线节点管理
  getCustomNodes: (params) => api.get('/admin/custom-nodes', { params }),
  createCustomNode: (data) => api.post('/admin/custom-node', data),
  updateCustomNode: (id, data) => api.put(`/admin/custom-node/${id}`, data),
  deleteCustomNode: (id) => api.delete(`/admin/custom-node/${id}`),
  batchDeleteCustomNodes: (data) => api.post('/admin/custom-nodes/batch-delete', data),
  importCustomNodes: (data) => api.post('/admin/custom-nodes/import', data),
  batchAssignCustomNodes: (data) => api.post('/admin/custom-nodes/batch-assign', data),
  batchCancelCustomNodes: (data) => api.post('/admin/custom-nodes/batch-cancel', data),
  // 专线节点用户分配
  getCustomNodeUsers: (id) => api.get(`/admin/custom-node/${id}/users`),
  assignCustomNodeUsers: (id, data) => api.post(`/admin/custom-node/${id}/users`, data),
  removeCustomNodeUser: (id, uid) => api.delete(`/admin/custom-node/${id}/user/${uid}`),
  removeCustomNodeAllUsers: (id) => api.delete(`/admin/custom-node/${id}/users`),
  // 用户简化列表
  getUsersSimple: (params) => api.get('/admin/users-simple', { params }),
  // 知识库管理
  getKnowledgeCategories: () => api.get('/admin/knowledge/categories'),
  createKnowledgeCategory: (data) => api.post('/admin/knowledge/category', data),
  updateKnowledgeCategory: (id, data) => api.put(`/admin/knowledge/category/${id}`, data),
  deleteKnowledgeCategory: (id) => api.delete(`/admin/knowledge/category/${id}`),
  getKnowledgeArticles: (params) => api.get('/admin/knowledge/articles', { params }),
  createKnowledgeArticle: (data) => api.post('/admin/knowledge/article', data),
  updateKnowledgeArticle: (id, data) => api.put(`/admin/knowledge/article/${id}`, data),
  deleteKnowledgeArticle: (id) => api.delete(`/admin/knowledge/article/${id}`),
  // 邮件测试
  testEmail: () => api.post('/admin/test-email'),
  // 邮件队列
  getEmailQueue: (params) => api.get('/admin/email-queue', { params }),
  retryEmail: (id) => api.post(`/admin/email-queue/${id}/retry`),
  getEmailQueueStats: () => api.get('/admin/email-queue/stats'),
  // 批量操作
  batchUsers: (data) => api.post('/admin/users/batch', data),
  batchOrders: (data) => api.post('/admin/orders/batch', data),
  batchServers: (data) => api.post('/admin/servers/batch', data),

}

export default api
