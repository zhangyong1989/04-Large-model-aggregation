import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useUiStore = defineStore('ui', () => {
  const menuOpen = ref(false)
  const aiPanelOpen = ref(false)
  const globalLoading = ref(false)

  function toggleMenu() {
    menuOpen.value = !menuOpen.value
    if (menuOpen.value) aiPanelOpen.value = false
  }

  function toggleAiPanel() {
    aiPanelOpen.value = !aiPanelOpen.value
    if (aiPanelOpen.value) menuOpen.value = false
  }

  function closeAll() {
    menuOpen.value = false
    aiPanelOpen.value = false
  }

  return { menuOpen, aiPanelOpen, globalLoading, toggleMenu, toggleAiPanel, closeAll }
})
