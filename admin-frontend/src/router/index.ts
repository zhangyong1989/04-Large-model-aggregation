import { createRouter, createWebHistory } from 'vue-router'
import AdminLayout from '../layouts/AdminLayout.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('../pages/login/Index.vue'),
      meta: { title: '登录', public: true },
    },
    {
      path: '/playground',
      name: 'Playground',
      component: () => import('../pages/playground/Index.vue'),
      meta: { title: 'Playground', public: true },
    },
    {
      path: '/',
      component: AdminLayout,
      redirect: '/dashboard',
      children: [
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('../pages/dashboard/Index.vue'),
          meta: { title: '仪表板', icon: 'DataBoard' },
        },
        {
          path: 'tenants',
          name: 'Tenants',
          component: () => import('../pages/tenant/Index.vue'),
          meta: { title: '租户管理', icon: 'User' },
        },
        {
          path: 'apikeys',
          name: 'ApiKeys',
          component: () => import('../pages/apikey/Index.vue'),
          meta: { title: 'API Key', icon: 'Key' },
        },
        {
          path: 'providers',
          name: 'Providers',
          component: () => import('../pages/provider/Index.vue'),
          meta: { title: '供应商', icon: 'Connection' },
        },
        {
          path: 'models',
          name: 'Models',
          component: () => import('../pages/model/Index.vue'),
          meta: { title: '模型管理', icon: 'Cpu' },
        },
        {
          path: 'billing',
          name: 'Billing',
          component: () => import('../pages/billing/Index.vue'),
          meta: { title: '账单 & 用量', icon: 'Wallet' },
        },
        {
          path: 'alerts',
          name: 'Alerts',
          component: () => import('../pages/alert/Index.vue'),
          meta: { title: '告警规则', icon: 'Bell' },
        },
        {
          path: 'experiments',
          name: 'Experiments',
          component: () => import('../pages/experiment/Index.vue'),
          meta: { title: 'A/B 实验', icon: 'TrendCharts' },
        },
        {
          path: 'content-filters',
          name: 'ContentFilters',
          component: () => import('../pages/content-filter/Index.vue'),
          meta: { title: '内容过滤', icon: 'Shield' },
        },
        {
          path: 'webhooks',
          name: 'Webhooks',
          component: () => import('../pages/webhook/Index.vue'),
          meta: { title: 'Webhook', icon: 'Link' },
        },
        {
          path: 'users',
          name: 'Users',
          component: () => import('../pages/user/Index.vue'),
          meta: { title: '用户管理', icon: 'UserFilled' },
        },
        {
          path: 'audit-logs',
          name: 'AuditLogs',
          component: () => import('../pages/audit/Index.vue'),
          meta: { title: '审计日志', icon: 'Document' },
        },
      ],
    },
  ],
})

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')
  if (to.meta.public || token) {
    next()
  } else {
    next('/login')
  }
})

export default router
