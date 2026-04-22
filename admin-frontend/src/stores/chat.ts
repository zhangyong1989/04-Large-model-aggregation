import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface ChatMessage {
  role: 'user' | 'assistant' | 'system'
  content: string
  timestamp: number
  actions?: AiAction[]
}

export interface AiAction {
  type: 'NAVIGATE' | 'SET_FILTER' | 'OPEN_DIALOG' | 'SHOW_DATA' | 'REFRESH' | 'OPEN_MENU' | 'CLOSE_MENU'
  payload?: Record<string, unknown>
}

export const useChatStore = defineStore('chat', () => {
  const messages = ref<ChatMessage[]>([])
  const isStreaming = ref(false)
  const abortController = ref<AbortController | null>(null)

  function addMessage(msg: ChatMessage) {
    messages.value.push(msg)
  }

  function appendToLast(text: string) {
    if (messages.value.length > 0) {
      messages.value[messages.value.length - 1].content += text
    }
  }

  function clearMessages() {
    messages.value = []
  }

  function stopStreaming() {
    if (abortController.value) {
      abortController.value.abort()
      abortController.value = null
    }
    isStreaming.value = false
  }

  return { messages, isStreaming, abortController, addMessage, appendToLast, clearMessages, stopStreaming }
})
