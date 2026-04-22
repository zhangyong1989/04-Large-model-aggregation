<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useNavStore } from '../stores/nav'
import FabGroup from '../components/FabGroup.vue'
import MenuDrawer from '../components/MenuDrawer.vue'
import AiPanel from '../components/AiPanel.vue'
import { ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const nav = useNavStore()

const pageTitle = computed(() => (route.meta?.title as string) || '')

// Track recent visits
watch(() => route.path, (path) => {
  const title = route.meta?.title as string
  const icon = route.meta?.icon as string
  if (title && icon) {
    nav.addVisit(path, title, icon)
  }
}, { immediate: true })

function handleLogout() {
  ElMessageBox.confirm('确定退出登录？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  }).then(() => {
    auth.logout()
    router.push('/login')
  }).catch(() => {})
}
</script>

<template>
  <div class="app-layout">
    <!-- Lightweight Header -->
    <header class="app-header">
      <div class="header-left">
        <div class="header-logo" @click="router.push('/dashboard')">
          <el-icon :size="22" color="var(--color-primary)"><Cpu /></el-icon>
          <span class="logo-text">LLM Gateway</span>
        </div>
        <el-divider direction="vertical" />
        <span class="page-title">{{ pageTitle }}</span>
      </div>
      <div class="header-right">
        <el-dropdown trigger="click" @command="handleLogout">
          <div class="user-avatar">
            <el-avatar :size="32" class="avatar-icon">
              {{ auth.displayName.charAt(0) }}
            </el-avatar>
            <span class="user-name">{{ auth.displayName }}</span>
            <el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </div>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item disabled>
                <el-icon><User /></el-icon>
                <span>{{ auth.role }}</span>
              </el-dropdown-item>
              <el-dropdown-item divided command="logout">
                <el-icon><SwitchButton /></el-icon>
                <span>退出登录</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <!-- Full-Width Main Content -->
    <main class="app-main">
      <router-view v-slot="{ Component }">
        <Transition name="page-fade" mode="out-in">
          <component :is="Component" />
        </Transition>
      </router-view>
    </main>

    <!-- Global Components -->
    <FabGroup />
    <MenuDrawer />
    <AiPanel />
  </div>
</template>

<style scoped>
.app-layout {
  min-height: 100vh;
  background: var(--color-bg);
  display: flex;
  flex-direction: column;
}

/* Header */
.app-header {
  height: 56px;
  background: rgba(255, 255, 255, 0.85);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--color-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  position: sticky;
  top: 0;
  z-index: 1000;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-logo {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  transition: opacity 0.15s;
}

.header-logo:hover {
  opacity: 0.8;
}

.logo-text {
  font-size: 16px;
  font-weight: 700;
  background: linear-gradient(135deg, var(--color-primary), #8b5cf6);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.page-title {
  font-size: 15px;
  font-weight: 500;
  color: var(--color-text);
}

.header-right {
  display: flex;
  align-items: center;
}

.user-avatar {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: var(--radius-sm);
  transition: background 0.15s;
}

.user-avatar:hover {
  background: var(--color-bg);
}

.avatar-icon {
  background: linear-gradient(135deg, var(--color-primary), #8b5cf6) !important;
  color: #fff !important;
  font-weight: 600;
  font-size: 14px;
}

.user-name {
  font-size: 14px;
  color: var(--color-text);
  font-weight: 500;
}

/* Main Content */
.app-main {
  flex: 1;
  padding: 24px;
  max-width: 1400px;
  width: 100%;
  margin: 0 auto;
}

/* Responsive */
@media (max-width: 768px) {
  .app-header {
    padding: 0 16px;
  }
  .logo-text {
    display: none;
  }
  .user-name {
    display: none;
  }
  .app-main {
    padding: 16px;
  }
}
</style>
