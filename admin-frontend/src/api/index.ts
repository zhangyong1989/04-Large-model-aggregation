import axios from 'axios'
import { ElMessage } from 'element-plus'

const api = axios.create({
  baseURL: '/admin/v1',
  timeout: 15000,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token') || ''
  if (token) {
    config.headers['Authorization'] = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      if (!window.location.pathname.startsWith('/login')) {
        window.location.href = '/login'
      }
      return Promise.reject(err)
    }
    const msg = err.response?.data?.error?.message || err.message
    ElMessage.error(msg)
    return Promise.reject(err)
  }
)

// ---- Tenant ----
export const listTenants = (page = 1, pageSize = 20) =>
  api.get('/tenants', { params: { page, page_size: pageSize } })

export const getTenant = (id: number) =>
  api.get(`/tenants/${id}`)

export const createTenant = (data: Record<string, unknown>) =>
  api.post('/tenants', data)

export const updateBudget = (id: number, data: Record<string, unknown>) =>
  api.put(`/tenants/${id}/budget`, data)

// ---- API Key ----
export const listKeys = (tenantId: number) =>
  api.get(`/tenants/${tenantId}/keys`)

export const createKey = (tenantId: number, data: Record<string, unknown>) =>
  api.post(`/tenants/${tenantId}/keys`, data)

export const revokeKey = (tenantId: number, keyId: number) =>
  api.delete(`/tenants/${tenantId}/keys/${keyId}`)

// ---- Provider ----
export const listProviders = () =>
  api.get('/providers')

export const createProvider = (data: Record<string, unknown>) =>
  api.post('/providers', data)

export const updateProviderStatus = (id: string, status: number) =>
  api.put(`/providers/${id}/status`, { status })

// ---- Model ----
export const listModels = () =>
  api.get('/models')

export const createModel = (data: Record<string, unknown>) =>
  api.post('/models', data)

export const updateModel = (id: string, data: Record<string, unknown>) =>
  api.put(`/models/${id}`, data)

// ---- Billing ----
export const billingSummary = (params: Record<string, unknown>) =>
  api.get('/billing/summary', { params })

export const billingUsage = (params: Record<string, unknown>) =>
  api.get('/billing/usage', { params })

export const dashboardMetrics = (yearMonth?: string) =>
  api.get('/dashboard/metrics', { params: { year_month: yearMonth } })

export const dashboardRealtime = () =>
  api.get('/dashboard/realtime')

export const dashboardTrend = (days = 7) =>
  api.get('/dashboard/trend', { params: { days } })

export const providersHealth = () =>
  api.get('/providers/health')

export const recentAlerts = (limit = 5) =>
  api.get('/dashboard/alerts', { params: { limit } })

// ---- Alert ----
export const listAlertRules = (page = 1, pageSize = 20) =>
  api.get('/alerts', { params: { page, page_size: pageSize } })

export const createAlertRule = (data: Record<string, unknown>) =>
  api.post('/alerts', data)

export const updateAlertRule = (id: number, data: Record<string, unknown>) =>
  api.put(`/alerts/${id}`, data)

export const deleteAlertRule = (id: number) =>
  api.delete(`/alerts/${id}`)

export const toggleAlertRule = (id: number) =>
  api.put(`/alerts/${id}/toggle`)

export const listAlertHistory = (params: Record<string, unknown>) =>
  api.get('/alerts/history', { params })

export const resolveAlert = (id: number) =>
  api.put(`/alerts/history/${id}/resolve`)

// ---- A/B Experiments ----
export const listExperiments = (status?: string) =>
  api.get('/experiments', { params: status ? { status } : {} })

export const createExperiment = (data: Record<string, unknown>) =>
  api.post('/experiments', data)

export const updateExperiment = (id: number, data: Record<string, unknown>) =>
  api.put(`/experiments/${id}`, data)

export const deleteExperiment = (id: number) =>
  api.delete(`/experiments/${id}`)

export const updateExperimentStatus = (id: number, status: string) =>
  api.put(`/experiments/${id}/status`, { status })

export const getExperimentResults = (id: number) =>
  api.get(`/experiments/${id}/results`)

// ---- Auth (Phase 5) ----
export const adminLogin = (username: string, password: string) =>
  api.post('/login', { username, password })

export const getCurrentUser = () =>
  api.get('/auth/me')

export const changePassword = (oldPassword: string, newPassword: string) =>
  api.put('/auth/password', { old_password: oldPassword, new_password: newPassword })

export const listAdminUsers = () =>
  api.get('/users')

export const createAdminUser = (data: Record<string, unknown>) =>
  api.post('/users', data)

export const updateAdminUser = (id: number, data: Record<string, unknown>) =>
  api.put(`/users/${id}`, data)

export const deleteAdminUser = (id: number) =>
  api.delete(`/users/${id}`)

// ---- Content Filter (Phase 5) ----
export const listContentFilters = () =>
  api.get('/content-filters')

export const createContentFilter = (data: Record<string, unknown>) =>
  api.post('/content-filters', data)

export const updateContentFilter = (id: number, data: Record<string, unknown>) =>
  api.put(`/content-filters/${id}`, data)

export const deleteContentFilter = (id: number) =>
  api.delete(`/content-filters/${id}`)

// ---- Webhooks (Phase 5) ----
export const listWebhooks = () =>
  api.get('/webhooks')

export const createWebhook = (data: Record<string, unknown>) =>
  api.post('/webhooks', data)

export const updateWebhook = (id: number, data: Record<string, unknown>) =>
  api.put(`/webhooks/${id}`, data)

export const deleteWebhook = (id: number) =>
  api.delete(`/webhooks/${id}`)

// ---- Audit Log (Phase 5) ----
export const listAuditLogs = (params: Record<string, unknown>) =>
  api.get('/audit-logs', { params })

// ---- Cache (Phase 5) ----
export const getCacheStats = () =>
  api.get('/cache/stats')

export const purgeCache = () =>
  api.delete('/cache')

// ---- AI Chat Assistant ----
export const aiChatModels = () =>
  api.get('/ai/models')

export default api
