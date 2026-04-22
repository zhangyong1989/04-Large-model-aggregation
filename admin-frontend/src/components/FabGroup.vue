<script setup lang="ts">
import { useUiStore } from '../stores/ui'

const ui = useUiStore()
</script>

<template>
  <div class="fab-group">
    <button
      class="fab fab--ai"
      :class="{ 'fab--active': ui.aiPanelOpen }"
      @click="ui.toggleAiPanel()"
      title="AI 助手"
    >
      <el-icon :size="22">
        <component :is="ui.aiPanelOpen ? 'Close' : 'ChatDotSquare'" />
      </el-icon>
    </button>
    <button
      class="fab fab--menu"
      :class="{ 'fab--active': ui.menuOpen }"
      @click="ui.toggleMenu()"
      title="导航菜单"
    >
      <el-icon :size="20">
        <component :is="ui.menuOpen ? 'Close' : 'Menu'" />
      </el-icon>
    </button>
  </div>
</template>

<style scoped>
.fab-group {
  position: fixed;
  right: 24px;
  bottom: 24px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  z-index: 2000;
}

.fab {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-lg);
  border: none;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
  outline: none;
}

.fab:hover {
  transform: scale(1.08);
}

.fab:active {
  transform: scale(0.95);
}

.fab--ai {
  background: linear-gradient(135deg, #6366f1, #8b5cf6);
  color: #fff;
  box-shadow: var(--shadow-fab);
}

.fab--ai:hover {
  box-shadow: 0 6px 24px rgba(99, 102, 241, 0.4);
}

.fab--menu {
  background: #f4f5f7;
  color: var(--color-text);
  box-shadow: var(--shadow-sm);
}

.fab--menu:hover {
  background: #e8eaed;
  box-shadow: var(--shadow-md);
}

.fab--active {
  transform: rotate(90deg);
}

.fab--active:hover {
  transform: rotate(90deg) scale(1.08);
}
</style>
