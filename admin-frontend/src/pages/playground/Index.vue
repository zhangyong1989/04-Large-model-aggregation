<script setup lang="ts">
import { ref, reactive, nextTick, onMounted, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js'

// ─── Markdown renderer ───
const md = new MarkdownIt({
  html: false,
  linkify: true,
  typographer: true,
  highlight(str: string, lang: string) {
    if (lang && hljs.getLanguage(lang)) {
      try {
        return `<pre class="hljs"><code>${hljs.highlight(str, { language: lang }).value}</code></pre>`
      } catch { /* fallback */ }
    }
    return `<pre class="hljs"><code>${md.utils.escapeHtml(str)}</code></pre>`
  },
})

// ─── Types ───
interface ChatMessage {
  role: 'system' | 'user' | 'assistant'
  content: string
}

interface ModelOption {
  id: string
  owned_by: string
}

// ─── State ───
const apiKey = ref(localStorage.getItem('playground_api_key') || '')
const apiKeyVisible = ref(false)
const selectedModel = ref(localStorage.getItem('playground_model') || 'gpt-4o')
const systemPrompt = ref(localStorage.getItem('playground_system_prompt') || '')
const showSystemPrompt = ref(false)
const userInput = ref('')
const messages = reactive<ChatMessage[]>([])
const isStreaming = ref(false)
const models = ref<ModelOption[]>([])
const chatContainer = ref<HTMLElement | null>(null)
const inputRef = ref<HTMLTextAreaElement | null>(null)
const abortController = ref<AbortController | null>(null)

// persist settings
watch(apiKey, (v) => localStorage.setItem('playground_api_key', v))
watch(selectedModel, (v) => localStorage.setItem('playground_model', v))
watch(systemPrompt, (v) => localStorage.setItem('playground_system_prompt', v))

const renderedMessages = computed(() =>
  messages
    .filter((m) => m.role !== 'system')
    .map((m) => ({
      ...m,
      html: m.role === 'assistant' ? md.render(m.content || '') : '',
    }))
)

// ─── Fetch models ───
async function fetchModels() {
  if (!apiKey.value) return
  try {
    const resp = await fetch('/v1/models', {
      headers: { Authorization: `Bearer ${apiKey.value}` },
    })
    if (!resp.ok) throw new Error(`${resp.status}`)
    const data = await resp.json()
    models.value = (data.data || []).map((m: any) => ({
      id: m.id,
      owned_by: m.owned_by || '',
    }))
  } catch {
    // silently fail, user can still type model name
  }
}

onMounted(fetchModels)
watch(apiKey, () => fetchModels())

// ─── Scroll to bottom ───
function scrollToBottom() {
  nextTick(() => {
    if (chatContainer.value) {
      chatContainer.value.scrollTop = chatContainer.value.scrollHeight
    }
  })
}

// ─── Send message ───
async function sendMessage() {
  const content = userInput.value.trim()
  if (!content) return
  if (!apiKey.value) {
    ElMessage.warning('请先配置 API Key')
    return
  }

  messages.push({ role: 'user', content })
  userInput.value = ''
  scrollToBottom()

  // build request messages
  const reqMessages: ChatMessage[] = []
  if (systemPrompt.value.trim()) {
    reqMessages.push({ role: 'system', content: systemPrompt.value.trim() })
  }
  reqMessages.push(...messages.filter((m) => m.role !== 'system'))

  // add placeholder for assistant
  messages.push({ role: 'assistant', content: '' })
  const assistantIdx = messages.length - 1
  isStreaming.value = true

  const controller = new AbortController()
  abortController.value = controller

  try {
    const resp = await fetch('/v1/chat/completions', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${apiKey.value}`,
      },
      body: JSON.stringify({
        model: selectedModel.value,
        messages: reqMessages,
        stream: true,
      }),
      signal: controller.signal,
    })

    if (!resp.ok) {
      const err = await resp.text()
      throw new Error(err || `HTTP ${resp.status}`)
    }

    const reader = resp.body?.getReader()
    if (!reader) throw new Error('No response body')

    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()
      if (done) break

      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''

      for (const line of lines) {
        if (!line.startsWith('data: ')) continue
        const data = line.slice(6)
        if (data === '[DONE]') break

        try {
          const chunk = JSON.parse(data)
          const delta = chunk.choices?.[0]?.delta?.content || ''
          if (delta) {
            messages[assistantIdx].content += delta
            scrollToBottom()
          }
        } catch { /* skip malformed chunk */ }
      }
    }
  } catch (err: any) {
    if (err.name === 'AbortError') {
      messages[assistantIdx].content += '\n\n*[已停止]*'
    } else {
      messages[assistantIdx].content = `❌ 请求失败: ${err.message}`
    }
  } finally {
    isStreaming.value = false
    abortController.value = null
    scrollToBottom()
  }
}

function stopStreaming() {
  abortController.value?.abort()
}

function clearChat() {
  messages.splice(0, messages.length)
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    sendMessage()
  }
}
</script>

<template>
  <div class="playground">
    <!-- Header -->
    <header class="pg-header">
      <div class="pg-header-left">
        <div class="pg-logo">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="1.5" fill="none" />
            <path d="M8 12l2.5 2.5L16 9" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          <span>Playground</span>
        </div>
      </div>
      <div class="pg-header-center">
        <el-select
          v-model="selectedModel"
          placeholder="选择模型"
          filterable
          allow-create
          class="model-select"
        >
          <el-option
            v-for="m in models"
            :key="m.id"
            :label="m.id"
            :value="m.id"
          >
            <span>{{ m.id }}</span>
            <span class="model-owner">{{ m.owned_by }}</span>
          </el-option>
        </el-select>
      </div>
      <div class="pg-header-right">
        <el-tooltip content="System Prompt" placement="bottom">
          <button class="icon-btn" :class="{ active: showSystemPrompt }" @click="showSystemPrompt = !showSystemPrompt">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 00.33 1.82l.06.06a2 2 0 010 2.83 2 2 0 01-2.83 0l-.06-.06a1.65 1.65 0 00-1.82-.33 1.65 1.65 0 00-1 1.51V21a2 2 0 01-4 0v-.09A1.65 1.65 0 009 19.4a1.65 1.65 0 00-1.82.33l-.06.06a2 2 0 01-2.83-2.83l.06-.06A1.65 1.65 0 004.68 15a1.65 1.65 0 00-1.51-1H3a2 2 0 010-4h.09A1.65 1.65 0 004.6 9a1.65 1.65 0 00-.33-1.82l-.06-.06a2 2 0 012.83-2.83l.06.06A1.65 1.65 0 009 4.68a1.65 1.65 0 001-1.51V3a2 2 0 014 0v.09a1.65 1.65 0 001 1.51 1.65 1.65 0 001.82-.33l.06-.06a2 2 0 012.83 2.83l-.06.06A1.65 1.65 0 0019.4 9a1.65 1.65 0 001.51 1H21a2 2 0 010 4h-.09a1.65 1.65 0 00-1.51 1z"/>
            </svg>
          </button>
        </el-tooltip>
        <el-tooltip content="新对话" placement="bottom">
          <button class="icon-btn" @click="clearChat">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
            </svg>
          </button>
        </el-tooltip>
      </div>
    </header>

    <!-- System Prompt Panel -->
    <transition name="slide">
      <div v-if="showSystemPrompt" class="system-prompt-panel">
        <textarea
          v-model="systemPrompt"
          placeholder="输入 System Prompt（可选）— 例如：你是一个专业的编程助手"
          class="system-prompt-input"
          rows="2"
        />
      </div>
    </transition>

    <!-- API Key Bar (only when not set) -->
    <div v-if="!apiKey" class="api-key-banner">
      <div class="banner-content">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 11-7.778 7.778 5.5 5.5 0 017.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"/>
        </svg>
        <span>请输入您的 API Key 以开始使用</span>
        <input
          v-model="apiKey"
          type="password"
          placeholder="sk-..."
          class="api-key-input-inline"
          @keyup.enter="fetchModels"
        />
      </div>
    </div>

    <!-- Chat Area -->
    <div ref="chatContainer" class="chat-area">
      <!-- Empty state -->
      <div v-if="renderedMessages.length === 0" class="empty-state">
        <div class="empty-icon">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1" stroke-linecap="round" stroke-linejoin="round" opacity="0.3">
            <path d="M21 15a2 2 0 01-2 2H7l-4 4V5a2 2 0 012-2h14a2 2 0 012 2z"/>
          </svg>
        </div>
        <h3>开始对话</h3>
        <p>选择一个模型，输入您的问题</p>
      </div>

      <!-- Messages -->
      <div
        v-for="(msg, idx) in renderedMessages"
        :key="idx"
        class="message-row"
        :class="msg.role"
      >
        <div class="message-avatar">
          <span v-if="msg.role === 'user'">You</span>
          <span v-else>AI</span>
        </div>
        <div class="message-body">
          <div v-if="msg.role === 'user'" class="message-text user-text">{{ msg.content }}</div>
          <div
            v-else
            class="message-text assistant-text markdown-body"
            v-html="msg.html || '<span class=\'typing-cursor\'></span>'"
          />
        </div>
      </div>
    </div>

    <!-- Input Area -->
    <div class="input-area">
      <div class="input-wrapper">
        <!-- API Key indicator -->
        <button
          v-if="apiKey"
          class="key-indicator"
          :class="{ visible: apiKeyVisible }"
          @click="apiKeyVisible = !apiKeyVisible"
          title="点击查看/隐藏 API Key"
        >
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 11-7.778 7.778 5.5 5.5 0 017.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"/>
          </svg>
          <span>{{ apiKeyVisible ? apiKey.slice(0, 20) + '...' : apiKey.slice(0, 10) + '***' }}</span>
          <span class="key-clear" @click.stop="apiKey = ''" title="清除 Key">×</span>
        </button>
        <textarea
          ref="inputRef"
          v-model="userInput"
          :placeholder="apiKey ? '输入消息... (Enter 发送, Shift+Enter 换行)' : '请先配置 API Key'"
          :disabled="!apiKey"
          class="chat-input"
          rows="1"
          @keydown="handleKeydown"
          @input="(e: Event) => { const t = e.target as HTMLTextAreaElement; t.style.height = 'auto'; t.style.height = Math.min(t.scrollHeight, 160) + 'px' }"
        />
        <button
          v-if="isStreaming"
          class="send-btn stop"
          @click="stopStreaming"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor">
            <rect x="6" y="6" width="12" height="12" rx="2"/>
          </svg>
        </button>
        <button
          v-else
          class="send-btn"
          :disabled="!userInput.trim() || !apiKey"
          @click="sendMessage"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/>
          </svg>
        </button>
      </div>
      <div class="input-footer">
        <span>{{ selectedModel }}</span>
        <span v-if="messages.length">· {{ messages.filter(m => m.role !== 'system').length }} 条消息</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* ═══ Base ═══ */
.playground {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #fafbfc;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', sans-serif;
  color: #1a1a2e;
}

/* ═══ Header ═══ */
.pg-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  height: 56px;
  background: rgba(255, 255, 255, 0.85);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid rgba(0, 0, 0, 0.06);
  flex-shrink: 0;
}

.pg-header-left,
.pg-header-right {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 180px;
}

.pg-header-right {
  justify-content: flex-end;
}

.pg-logo {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #2d3748;
  letter-spacing: -0.3px;
}

.pg-logo svg {
  color: #6366f1;
}

.model-select {
  width: 240px;
}

.model-select :deep(.el-input__inner) {
  border-radius: 10px;
  background: #f4f5f7;
  border: 1px solid transparent;
  font-size: 13px;
  transition: all 0.2s;
}

.model-select :deep(.el-input__inner:focus) {
  border-color: #6366f1;
  background: #fff;
}

.model-owner {
  float: right;
  font-size: 11px;
  color: #a0aec0;
}

.icon-btn {
  width: 36px;
  height: 36px;
  border: none;
  background: transparent;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: #718096;
  transition: all 0.2s;
}

.icon-btn:hover {
  background: #f0f1f3;
  color: #2d3748;
}

.icon-btn.active {
  background: #eef2ff;
  color: #6366f1;
}

/* ═══ System Prompt ═══ */
.system-prompt-panel {
  padding: 12px 24px;
  background: rgba(255, 255, 255, 0.6);
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  flex-shrink: 0;
}

.system-prompt-input {
  width: 100%;
  padding: 10px 14px;
  border: 1px solid #e8ecf1;
  border-radius: 10px;
  font-size: 13px;
  font-family: inherit;
  resize: none;
  background: #f8f9fb;
  color: #4a5568;
  outline: none;
  transition: border-color 0.2s;
}

.system-prompt-input:focus {
  border-color: #6366f1;
  background: #fff;
}

.system-prompt-input::placeholder {
  color: #a0aec0;
}

.slide-enter-active,
.slide-leave-active {
  transition: all 0.25s ease;
  overflow: hidden;
}

.slide-enter-from,
.slide-leave-to {
  max-height: 0;
  opacity: 0;
  padding-top: 0;
  padding-bottom: 0;
}

.slide-enter-to,
.slide-leave-from {
  max-height: 120px;
  opacity: 1;
}

/* ═══ API Key Banner ═══ */
.api-key-banner {
  padding: 16px 24px;
  flex-shrink: 0;
}

.banner-content {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 20px;
  background: linear-gradient(135deg, #eef2ff 0%, #faf5ff 100%);
  border-radius: 14px;
  border: 1px solid rgba(99, 102, 241, 0.12);
  color: #4338ca;
  font-size: 14px;
}

.api-key-input-inline {
  flex: 1;
  max-width: 400px;
  padding: 8px 14px;
  border: 1px solid rgba(99, 102, 241, 0.2);
  border-radius: 8px;
  font-size: 13px;
  font-family: 'SF Mono', Monaco, monospace;
  background: rgba(255, 255, 255, 0.8);
  outline: none;
  color: #2d3748;
  transition: border-color 0.2s;
}

.api-key-input-inline:focus {
  border-color: #6366f1;
}

/* ═══ Chat Area ═══ */
.chat-area {
  flex: 1;
  overflow-y: auto;
  padding: 24px 0;
  scroll-behavior: smooth;
}

.chat-area::-webkit-scrollbar {
  width: 6px;
}

.chat-area::-webkit-scrollbar-thumb {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 3px;
}

/* ═══ Empty State ═══ */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #a0aec0;
  user-select: none;
}

.empty-state h3 {
  margin: 16px 0 6px;
  font-size: 18px;
  font-weight: 500;
  color: #718096;
}

.empty-state p {
  font-size: 14px;
  margin: 0;
}

/* ═══ Message ═══ */
.message-row {
  display: flex;
  gap: 16px;
  padding: 8px 24px;
  max-width: 800px;
  margin: 0 auto;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}

.message-row.user {
  padding-top: 20px;
}

.message-avatar {
  width: 32px;
  height: 32px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
  letter-spacing: 0.3px;
}

.message-row.user .message-avatar {
  background: linear-gradient(135deg, #6366f1, #8b5cf6);
  color: #fff;
}

.message-row.assistant .message-avatar {
  background: linear-gradient(135deg, #10b981, #06b6d4);
  color: #fff;
}

.message-body {
  flex: 1;
  min-width: 0;
  padding-top: 4px;
}

.message-text {
  font-size: 14.5px;
  line-height: 1.7;
  word-break: break-word;
}

.user-text {
  color: #1a1a2e;
  white-space: pre-wrap;
}

/* ═══ Markdown ═══ */
.markdown-body {
  color: #2d3748;
}

.markdown-body :deep(p) {
  margin: 0.4em 0;
}

.markdown-body :deep(pre.hljs) {
  background: #1e2030;
  border-radius: 10px;
  padding: 16px;
  margin: 10px 0;
  overflow-x: auto;
  font-size: 13px;
  line-height: 1.6;
}

.markdown-body :deep(pre.hljs code) {
  color: #c9d1d9;
  font-family: 'SF Mono', 'Fira Code', Monaco, monospace;
}

.markdown-body :deep(code:not(pre code)) {
  background: #eef2ff;
  color: #4338ca;
  padding: 2px 6px;
  border-radius: 5px;
  font-size: 0.88em;
  font-family: 'SF Mono', 'Fira Code', Monaco, monospace;
}

.markdown-body :deep(ul),
.markdown-body :deep(ol) {
  padding-left: 1.5em;
  margin: 0.4em 0;
}

.markdown-body :deep(table) {
  border-collapse: collapse;
  margin: 0.6em 0;
  width: 100%;
}

.markdown-body :deep(th),
.markdown-body :deep(td) {
  border: 1px solid #e2e8f0;
  padding: 8px 12px;
  text-align: left;
  font-size: 13px;
}

.markdown-body :deep(th) {
  background: #f7fafc;
  font-weight: 600;
}

.markdown-body :deep(blockquote) {
  border-left: 3px solid #6366f1;
  margin: 0.6em 0;
  padding: 4px 16px;
  color: #4a5568;
  background: #f8f9fb;
  border-radius: 0 8px 8px 0;
}

.markdown-body :deep(hr) {
  border: none;
  border-top: 1px solid #e2e8f0;
  margin: 1em 0;
}

/* ═══ Typing Cursor ═══ */
.typing-cursor::after {
  content: '';
  display: inline-block;
  width: 8px;
  height: 18px;
  background: #6366f1;
  border-radius: 2px;
  margin-left: 2px;
  animation: blink 1s infinite;
  vertical-align: text-bottom;
}

@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

/* ═══ Input Area ═══ */
.input-area {
  padding: 16px 24px 20px;
  flex-shrink: 0;
}

.input-wrapper {
  max-width: 800px;
  margin: 0 auto;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  display: flex;
  flex-direction: column;
  padding: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.04);
  transition: border-color 0.2s, box-shadow 0.2s;
}

.input-wrapper:focus-within {
  border-color: #6366f1;
  box-shadow: 0 2px 20px rgba(99, 102, 241, 0.1);
}

.key-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  margin: 0 4px 4px;
  background: #f4f5f7;
  border: none;
  border-radius: 8px;
  font-size: 11px;
  color: #718096;
  cursor: pointer;
  font-family: 'SF Mono', Monaco, monospace;
  transition: background 0.2s;
  width: fit-content;
}

.key-indicator:hover {
  background: #edf2f7;
}

.key-clear {
  font-size: 14px;
  color: #a0aec0;
  margin-left: 4px;
  font-family: sans-serif;
}

.key-clear:hover {
  color: #e53e3e;
}

.chat-input {
  border: none;
  outline: none;
  font-size: 14.5px;
  font-family: inherit;
  line-height: 1.5;
  resize: none;
  padding: 4px 8px;
  color: #1a1a2e;
  background: transparent;
  min-height: 24px;
  max-height: 160px;
}

.chat-input::placeholder {
  color: #a0aec0;
}

.chat-input:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.send-btn {
  position: absolute;
  right: 12px;
  bottom: 10px;
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s;
  background: #6366f1;
  color: #fff;
}

.send-btn:hover:not(:disabled) {
  background: #4f46e5;
  transform: scale(1.05);
}

.send-btn:disabled {
  background: #e2e8f0;
  color: #a0aec0;
  cursor: not-allowed;
}

.send-btn.stop {
  background: #ef4444;
}

.send-btn.stop:hover {
  background: #dc2626;
}

.input-wrapper {
  position: relative;
}

.input-footer {
  max-width: 800px;
  margin: 6px auto 0;
  font-size: 11px;
  color: #a0aec0;
  padding: 0 4px;
}
</style>
