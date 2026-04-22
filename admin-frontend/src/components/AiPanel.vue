<script setup lang="ts">
import { ref, nextTick, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUiStore } from '../stores/ui'
import { useChatStore } from '../stores/chat'
import { aiChatModels } from '../api'
import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js'

const router = useRouter()
const ui = useUiStore()
const chat = useChatStore()

const input = ref('')
const chatContainer = ref<HTMLElement>()

// ---- Model Selection ----
interface ModelOption { id: string; provider_id: string }
const models = ref<ModelOption[]>([])
const selectedModel = ref(localStorage.getItem('ai_panel_model') || '')
const modelsLoading = ref(false)

async function fetchModels() {
  modelsLoading.value = true
  try {
    const { data } = await aiChatModels()
    models.value = data.data || []
    // Auto-select first model if none selected or previous selection no longer exists
    if (models.value.length > 0 && !models.value.find(m => m.id === selectedModel.value)) {
      selectedModel.value = models.value[0].id
    }
  } catch { /* ignore */ }
  finally { modelsLoading.value = false }
}

watch(selectedModel, (v) => {
  localStorage.setItem('ai_panel_model', v)
})

// Fetch models when panel opens (ensures fresh list)
watch(() => ui.aiPanelOpen, (open) => {
  if (open && models.value.length === 0) fetchModels()
})

onMounted(fetchModels)

const md: MarkdownIt = new MarkdownIt({
  html: false,
  linkify: true,
  highlight(str: string, lang: string): string {
    if (lang && hljs.getLanguage(lang)) {
      try { return hljs.highlight(str, { language: lang }).value } catch { /* ignore */ }
    }
    return ''
  },
})

function scrollToBottom() {
  nextTick(() => {
    if (chatContainer.value) {
      chatContainer.value.scrollTop = chatContainer.value.scrollHeight
    }
  })
}

watch(() => chat.messages.length, scrollToBottom)

// ---- Local Intent Matching ----
interface NavIntent {
  keywords: string[]
  route: string
  label: string
}

const navIntents: NavIntent[] = [
  { keywords: ['仪表板', '仪表盘', '看板', 'dashboard', '首页', '概览', '总览'], route: '/dashboard', label: '仪表板' },
  { keywords: ['租户', 'tenant', '客户'], route: '/tenants', label: '租户管理' },
  { keywords: ['apikey', 'api key', 'key', '密钥', 'api密钥'], route: '/apikeys', label: 'API Key 管理' },
  { keywords: ['供应商', 'provider', '服务商'], route: '/providers', label: '供应商管理' },
  { keywords: ['模型', 'model'], route: '/models', label: '模型管理' },
  { keywords: ['账单', '用量', 'billing', '费用', '消费', '花费'], route: '/billing', label: '账单 & 用量' },
  { keywords: ['告警', '警告', 'alert', '报警'], route: '/alerts', label: '告警规则' },
  { keywords: ['实验', 'experiment', 'ab', 'a/b'], route: '/experiments', label: 'A/B 实验' },
  { keywords: ['内容过滤', '过滤', 'filter', '安全'], route: '/content-filters', label: '内容过滤' },
  { keywords: ['webhook', '回调'], route: '/webhooks', label: 'Webhook 管理' },
  { keywords: ['用户', 'user', '管理员', '账号'], route: '/users', label: '用户管理' },
  { keywords: ['审计', '日志', 'audit', 'log'], route: '/audit-logs', label: '审计日志' },
  { keywords: ['playground', '对话', '聊天', '测试'], route: '/playground', label: 'Playground' },
]

// Check if the message matches a navigation intent
function matchNavIntent(text: string): NavIntent | null {
  const lower = text.toLowerCase().trim()
  // Direct keyword matching — check if text contains navigation-related words
  const navTriggers = ['打开', '去', '跳转', '进入', '查看', '管理', '到', '看看', '显示', 'open', 'go', 'show', 'navigate']
  const hasNavTrigger = navTriggers.some(t => lower.includes(t)) || lower.length <= 10 // short input likely navigation

  for (const intent of navIntents) {
    if (intent.keywords.some(kw => lower.includes(kw))) {
      if (hasNavTrigger || lower.length <= 10) {
        return intent
      }
    }
  }
  return null
}

// Handle a matched navigation action
function executeNavigation(intent: NavIntent) {
  if (intent.route === '/playground') {
    window.open('/playground', '_blank')
    chat.appendToLast(`已为您打开 **${intent.label}**（新窗口）✨`)
  } else {
    router.push(intent.route)
    ui.aiPanelOpen = false
    chat.appendToLast(`已为您跳转到 **${intent.label}** ✨`)
  }
}

// ---- Quick Action Suggestions ----
const quickActions = [
  { label: '📊 仪表板', text: '打开仪表板' },
  { label: '👥 租户管理', text: '打开租户管理' },
  { label: '🔧 供应商', text: '打开供应商' },
  { label: '💰 账单用量', text: '查看账单' },
]

function handleQuickAction(text: string) {
  input.value = text
  sendMessage()
}

// ---- Send Message ----
async function sendMessage() {
  const text = input.value.trim()
  if (!text || chat.isStreaming) return

  input.value = ''
  chat.addMessage({ role: 'user', content: text, timestamp: Date.now() })

  // Step 1: Try local intent matching first
  const navMatch = matchNavIntent(text)
  if (navMatch) {
    chat.addMessage({ role: 'assistant', content: '', timestamp: Date.now() })
    executeNavigation(navMatch)
    scrollToBottom()
    return
  }

  // Step 2: Fallback to backend AI chat (/admin/v1/ai/chat)
  chat.addMessage({ role: 'assistant', content: '', timestamp: Date.now() })
  chat.isStreaming = true

  const controller = new AbortController()
  chat.abortController = controller

  try {
    const token = localStorage.getItem('token') || ''
    const body = {
      model: selectedModel.value || undefined,
      messages: chat.messages
        .filter(m => m.role !== 'system')
        .slice(0, -1)  // exclude the empty assistant message we just added
        .slice(-10)
        .map(m => ({ role: m.role, content: m.content })),
      stream: true,
    }

    const resp = await fetch('/admin/v1/ai/chat', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
      },
      body: JSON.stringify(body),
      signal: controller.signal,
    })

    if (!resp.ok || !resp.body) {
      const errData = await resp.json().catch(() => ({}))
      const errMsg = (errData as Record<string, Record<string, string>>)?.error?.message || '请求失败'
      chat.appendToLast(`⚠️ ${errMsg}\n\n💡 提示：请确认系统已配置可用的模型和供应商`)
      chat.isStreaming = false
      return
    }

    const reader = resp.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })

      const lines = buffer.split('\n')
      buffer = lines.pop() || ''

      for (const line of lines) {
        const trimmed = line.trim()
        if (!trimmed.startsWith('data: ')) continue
        const data = trimmed.slice(6)
        if (data === '[DONE]') break
        try {
          const json = JSON.parse(data)
          const delta = json.choices?.[0]?.delta?.content
          if (delta) {
            chat.appendToLast(delta)
            scrollToBottom()
          }
        } catch { /* skip invalid json */ }
      }
    }
  } catch (err: unknown) {
    if (err instanceof Error && err.name !== 'AbortError') {
      chat.appendToLast('\n\n⚠️ 连接中断')
    }
  } finally {
    chat.isStreaming = false
    chat.abortController = null
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    sendMessage()
  }
}

function handleClose() {
  ui.aiPanelOpen = false
}
</script>

<template>
  <Teleport to="body">
    <Transition name="panel-slide">
      <div v-if="ui.aiPanelOpen" class="ai-panel">
        <!-- Header -->
        <div class="panel-header">
          <div class="panel-header__title">
            <el-icon :size="18"><ChatDotSquare /></el-icon>
            <span>AI 助手</span>
          </div>
          <div class="panel-header__actions">
            <el-button text size="small" @click="chat.clearMessages()" title="清空对话">
              <el-icon><Delete /></el-icon>
            </el-button>
            <el-button text size="small" @click="handleClose" title="关闭">
              <el-icon><Close /></el-icon>
            </el-button>
          </div>
        </div>

        <!-- Model Selector -->
        <div class="panel-model-bar">
          <el-select
            v-model="selectedModel"
            placeholder="选择模型"
            size="small"
            :loading="modelsLoading"
            filterable
            allow-create
            :teleported="false"
            class="model-select"
          >
            <el-option
              v-for="m in models"
              :key="m.id"
              :label="m.id"
              :value="m.id"
            >
              <span>{{ m.id }}</span>
              <span class="model-provider">{{ m.provider_id }}</span>
            </el-option>
          </el-select>
          <el-button text size="small" @click="fetchModels" :loading="modelsLoading" title="刷新模型列表">
            <el-icon><Refresh /></el-icon>
          </el-button>
        </div>

        <!-- Messages -->
        <div ref="chatContainer" class="panel-messages">
          <div v-if="chat.messages.length === 0" class="panel-empty">
            <div class="empty-icon-wrap">
              <el-icon :size="32" color="#fff"><ChatDotSquare /></el-icon>
            </div>
            <p class="empty-title">你好！我是 AI 助手</p>
            <p class="empty-desc">可以帮你快速跳转页面、查询数据</p>

            <!-- Quick Actions -->
            <div class="quick-actions">
              <button
                v-for="action in quickActions"
                :key="action.text"
                class="quick-btn"
                @click="handleQuickAction(action.text)"
              >
                {{ action.label }}
              </button>
            </div>
          </div>
          <div
            v-for="(msg, i) in chat.messages"
            :key="i"
            class="chat-msg"
            :class="`chat-msg--${msg.role}`"
          >
            <div class="chat-bubble" :class="`chat-bubble--${msg.role}`">
              <div
                v-if="msg.role === 'assistant'"
                class="md-content"
                v-html="md.render(msg.content || (chat.isStreaming && i === chat.messages.length - 1 ? '●' : ''))"
              />
              <span v-else>{{ msg.content }}</span>
            </div>
          </div>
        </div>

        <!-- Input -->
        <div class="panel-input">
          <el-input
            v-model="input"
            placeholder="试试输入 租户管理 或提问..."
            :autosize="{ minRows: 1, maxRows: 4 }"
            type="textarea"
            resize="none"
            @keydown="handleKeydown"
          />
          <el-button
            type="primary"
            :icon="chat.isStreaming ? 'VideoPause' : 'Promotion'"
            circle
            size="small"
            @click="chat.isStreaming ? chat.stopStreaming() : sendMessage()"
          />
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.ai-panel {
  position: fixed;
  right: 0;
  top: 0;
  bottom: 0;
  width: 420px;
  max-width: 100vw;
  background: var(--color-card);
  box-shadow: -4px 0 24px rgba(0, 0, 0, 0.08);
  z-index: 2010;
  display: flex;
  flex-direction: column;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--color-border);
}

.panel-header__title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text);
}

.panel-header__actions {
  display: flex;
  gap: 4px;
}

.panel-model-bar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 16px;
  border-bottom: 1px solid var(--color-border);
  background: var(--color-bg);
}

.model-select {
  flex: 1;
}

.model-select :deep(.el-select-dropdown__item) {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.model-provider {
  margin-left: 8px;
  font-size: 11px;
  color: var(--color-text-placeholder);
}

.panel-messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}

.panel-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: 8px;
  text-align: center;
}

.empty-icon-wrap {
  width: 56px;
  height: 56px;
  background: linear-gradient(135deg, #6366f1, #8b5cf6);
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 8px;
  box-shadow: 0 4px 16px rgba(99, 102, 241, 0.25);
}

.empty-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text);
  margin: 0;
}

.empty-desc {
  font-size: 14px;
  color: var(--color-text-placeholder);
  margin: 0;
}

.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
  justify-content: center;
}

.quick-btn {
  padding: 8px 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-xl);
  background: var(--color-card);
  color: var(--color-text);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.quick-btn:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
  background: var(--el-color-primary-light-9);
}

.chat-msg {
  margin-bottom: 12px;
  display: flex;
}

.chat-msg--user {
  justify-content: flex-end;
}

.chat-msg--assistant {
  justify-content: flex-start;
}

.chat-bubble {
  max-width: 85%;
  padding: 10px 14px;
  border-radius: var(--radius-md);
  font-size: 14px;
  line-height: 1.6;
  word-break: break-word;
}

.chat-bubble--user {
  background: var(--color-primary);
  color: #fff;
  border-bottom-right-radius: 4px;
}

.chat-bubble--assistant {
  background: var(--color-bg);
  color: var(--color-text);
  border: 1px solid var(--color-border);
  border-bottom-left-radius: 4px;
}

.md-content :deep(pre) {
  background: #1e293b;
  border-radius: var(--radius-sm);
  padding: 12px;
  margin: 8px 0;
  overflow-x: auto;
  font-size: 13px;
}

.md-content :deep(code) {
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
}

.md-content :deep(p) {
  margin: 4px 0;
}

.panel-input {
  padding: 12px 16px;
  border-top: 1px solid var(--color-border);
  display: flex;
  align-items: flex-end;
  gap: 8px;
}

.panel-input :deep(.el-textarea__inner) {
  border-radius: var(--radius-md);
  padding: 10px 14px;
}

/* Transition */
.panel-slide-enter-active {
  transition: transform 0.3s ease-out;
}
.panel-slide-leave-active {
  transition: transform 0.25s ease-in;
}
.panel-slide-enter-from,
.panel-slide-leave-to {
  transform: translateX(100%);
}
</style>
