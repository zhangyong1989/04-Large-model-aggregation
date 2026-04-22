<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useUiStore } from '../stores/ui'
import { useNavStore } from '../stores/nav'

const router = useRouter()
const ui = useUiStore()
const nav = useNavStore()

const searchQuery = ref('')

interface MenuGroup {
  label: string
  icon: string
  items: { path: string; title: string; icon: string; external?: boolean }[]
}

const menuGroups: MenuGroup[] = [
  {
    label: '概览',
    icon: 'DataBoard',
    items: [
      { path: '/dashboard', title: '仪表板', icon: 'DataBoard' },
    ],
  },
  {
    label: '租户运营',
    icon: 'User',
    items: [
      { path: '/tenants', title: '租户管理', icon: 'User' },
      { path: '/apikeys', title: 'API Key', icon: 'Key' },
      { path: '/billing', title: '账单 & 用量', icon: 'Wallet' },
    ],
  },
  {
    label: '系统配置',
    icon: 'Setting',
    items: [
      { path: '/providers', title: '供应商', icon: 'Connection' },
      { path: '/models', title: '模型管理', icon: 'Cpu' },
      { path: '/alerts', title: '告警规则', icon: 'Bell' },
      { path: '/content-filters', title: '内容过滤', icon: 'Shield' },
    ],
  },
  {
    label: '高级功能',
    icon: 'MagicStick',
    items: [
      { path: '/experiments', title: 'A/B 实验', icon: 'TrendCharts' },
      { path: '/webhooks', title: 'Webhook', icon: 'Link' },
      { path: '/playground', title: 'Playground', icon: 'ChatDotSquare', external: true },
    ],
  },
  {
    label: '系统管理',
    icon: 'Tools',
    items: [
      { path: '/users', title: '用户管理', icon: 'UserFilled' },
      { path: '/audit-logs', title: '审计日志', icon: 'Document' },
    ],
  },
]

const filteredGroups = computed(() => {
  const q = searchQuery.value.toLowerCase().trim()
  if (!q) return menuGroups
  return menuGroups
    .map((g) => ({
      ...g,
      items: g.items.filter((i) => i.title.toLowerCase().includes(q) || i.path.includes(q)),
    }))
    .filter((g) => g.items.length > 0)
})

function navigateTo(item: { path: string; title: string; icon: string; external?: boolean }) {
  if (item.external) {
    window.open(item.path, '_blank')
  } else {
    router.push(item.path)
    nav.addVisit(item.path, item.title, item.icon)
  }
  ui.menuOpen = false
}

function handleClose() {
  ui.menuOpen = false
}
</script>

<template>
  <Teleport to="body">
    <!-- Transparent overlay to close on outside click -->
    <div v-if="ui.menuOpen" class="menu-overlay" @click="handleClose" />
    <Transition name="menu-pop">
      <div v-if="ui.menuOpen" class="menu-popup" @click.stop>
        <!-- Search -->
        <div class="popup-search">
          <el-input
            v-model="searchQuery"
            placeholder="搜索菜单..."
            prefix-icon="Search"
            clearable
            size="default"
          />
        </div>

        <!-- Scrollable content -->
        <div class="popup-scroll">
          <!-- Recent Visits -->
          <div v-if="!searchQuery && nav.recentVisits.length > 0" class="popup-section">
            <div class="popup-section__title">
              <el-icon :size="13"><Clock /></el-icon>
              <span>最近访问</span>
            </div>
            <div
              v-for="item in nav.recentVisits.slice(0, 3)"
              :key="item.path"
              class="menu-item menu-item--recent"
              @click="navigateTo(item)"
            >
              <el-icon :size="15"><component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
            </div>
          </div>

          <!-- Menu Groups -->
          <div v-for="group in filteredGroups" :key="group.label" class="popup-section">
            <div class="popup-section__title">
              <el-icon :size="13"><component :is="group.icon" /></el-icon>
              <span>{{ group.label }}</span>
            </div>
            <div
              v-for="item in group.items"
              :key="item.path"
              class="menu-item"
              :class="{ 'menu-item--active': $route.path === item.path }"
              @click="navigateTo(item)"
            >
              <el-icon :size="15"><component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
              <el-icon v-if="item.external" :size="11" class="external-icon"><TopRight /></el-icon>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.menu-overlay {
  position: fixed;
  inset: 0;
  z-index: 2005;
}

.menu-popup {
  position: fixed;
  right: 24px;
  bottom: 96px; /* above the FAB group (24px bottom + 48px AI btn + 12px gap + 48px menu btn ≈ offset) */
  width: 260px;
  max-height: 70vh;
  background: rgba(255, 255, 255, 0.97);
  backdrop-filter: blur(16px);
  border-radius: var(--radius-lg);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12), 0 0 0 1px rgba(0, 0, 0, 0.04);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  z-index: 2010;
  transform-origin: bottom right;
}

.popup-search {
  padding: 12px 12px 8px;
  border-bottom: 1px solid var(--color-border);
}

.popup-scroll {
  flex: 1;
  overflow-y: auto;
  padding: 4px 0 8px;
  overscroll-behavior: contain;
}

.popup-section {
  padding: 4px 8px;
}

.popup-section__title {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  font-weight: 600;
  color: var(--color-text-placeholder);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  padding: 8px 8px 2px;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: 13px;
  color: var(--color-text);
  transition: background 0.12s ease, color 0.12s ease;
}

.menu-item:hover {
  background: var(--el-color-primary-light-9);
  color: var(--color-primary);
}

.menu-item--active {
  background: var(--el-color-primary-light-9);
  color: var(--color-primary);
  font-weight: 500;
}

.menu-item--recent {
  color: var(--color-text-secondary);
}

.external-icon {
  margin-left: auto;
  color: var(--color-text-placeholder);
}

/* Pop-up animation from bottom-right */
.menu-pop-enter-active {
  transition: opacity 0.2s ease-out, transform 0.2s ease-out;
}
.menu-pop-leave-active {
  transition: opacity 0.15s ease-in, transform 0.15s ease-in;
}
.menu-pop-enter-from,
.menu-pop-leave-to {
  opacity: 0;
  transform: scale(0.9) translateY(12px);
}
</style>
