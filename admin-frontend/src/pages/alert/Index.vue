<template>
  <div>
    <el-tabs v-model="activeTab">
      <!-- 告警规则 Tab -->
      <el-tab-pane label="告警规则" name="rules">
        <div style="margin-bottom: 16px">
          <el-button type="primary" @click="showCreateDialog = true">新增规则</el-button>
        </div>

        <el-table :data="rules" border stripe>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="name" label="规则名称" min-width="160" />
          <el-table-column prop="type" label="类型" width="140">
            <template #default="{ row }">
              <el-tag size="small">{{ typeLabels[row.type] || row.type }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="severity" label="严重级别" width="100">
            <template #default="{ row }">
              <el-tag :type="severityType(row.severity)" size="small">{{ row.severity }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="tenant_id" label="租户" width="80">
            <template #default="{ row }">
              {{ row.tenant_id === 0 ? '全局' : row.tenant_id }}
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-switch v-model="row.enabled" @change="onToggle(row)" />
            </template>
          </el-table-column>
          <el-table-column prop="silence_seconds" label="静默期" width="90">
            <template #default="{ row }">{{ Math.round(row.silence_seconds / 60) }} 分钟</template>
          </el-table-column>
          <el-table-column label="操作" width="160">
            <template #default="{ row }">
              <el-button size="small" @click="onEdit(row)">编辑</el-button>
              <el-button size="small" type="danger" @click="onDelete(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 告警历史 Tab -->
      <el-tab-pane label="告警历史" name="history">
        <div style="margin-bottom: 16px; display: flex; gap: 12px">
          <el-select v-model="historyFilters.severity" placeholder="严重级别" clearable style="width: 140px">
            <el-option label="Info" value="info" />
            <el-option label="Warning" value="warning" />
            <el-option label="Critical" value="critical" />
          </el-select>
          <el-select v-model="historyFilters.type" placeholder="规则类型" clearable style="width: 180px">
            <el-option v-for="(label, key) in typeLabels" :key="key" :label="label" :value="key" />
          </el-select>
          <el-button type="primary" @click="loadHistory">查询</el-button>
        </div>

        <el-table :data="historyRecords" border stripe>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="rule_name" label="规则名称" min-width="160" />
          <el-table-column prop="type" label="类型" width="140">
            <template #default="{ row }">
              <el-tag size="small">{{ typeLabels[row.type] || row.type }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="severity" label="级别" width="90">
            <template #default="{ row }">
              <el-tag :type="severityType(row.severity)" size="small">{{ row.severity }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="triggered_value" label="触发值" width="100" />
          <el-table-column prop="threshold_value" label="阈值" width="100" />
          <el-table-column prop="resolved" label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="row.resolved ? 'success' : 'danger'" size="small">
                {{ row.resolved ? '已解决' : '活跃' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="触发时间" width="180">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="!row.resolved" size="small" type="success" @click="onResolve(row)">解决</el-button>
            </template>
          </el-table-column>
        </el-table>

        <el-pagination
          v-if="historyTotal > 0"
          style="margin-top: 16px; justify-content: flex-end"
          background
          layout="total, prev, pager, next"
          :total="historyTotal"
          :page-size="20"
          v-model:current-page="historyPage"
          @current-change="loadHistory"
        />
      </el-tab-pane>
    </el-tabs>

    <!-- 创建 / 编辑对话框 -->
    <el-dialog v-model="showCreateDialog" :title="editingRule ? '编辑规则' : '新增规则'" width="600px">
      <el-form :model="ruleForm" label-width="100px">
        <el-form-item label="名称">
          <el-input v-model="ruleForm.name" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="ruleForm.type" style="width: 100%">
            <el-option v-for="(label, key) in typeLabels" :key="key" :label="label" :value="key" />
          </el-select>
        </el-form-item>
        <el-form-item label="严重级别">
          <el-select v-model="ruleForm.severity" style="width: 100%">
            <el-option label="Info" value="info" />
            <el-option label="Warning" value="warning" />
            <el-option label="Critical" value="critical" />
          </el-select>
        </el-form-item>
        <el-form-item label="租户 ID">
          <el-input-number v-model="ruleForm.tenant_id" :min="0" />
          <span style="margin-left: 8px; color: #999">0 = 全局</span>
        </el-form-item>
        <el-form-item label="条件 (JSON)">
          <el-input v-model="ruleForm.condition" type="textarea" :rows="3" placeholder='{"threshold": 0.8}' />
        </el-form-item>
        <el-form-item label="动作 (JSON)">
          <el-input v-model="ruleForm.actions" type="textarea" :rows="2" placeholder='["notify_admin"]' />
        </el-form-item>
        <el-form-item label="通知渠道">
          <el-input v-model="ruleForm.channels" type="textarea" :rows="2" placeholder='{"webhook_url": "https://..."}' />
        </el-form-item>
        <el-form-item label="静默期 (秒)">
          <el-input-number v-model="ruleForm.silence_seconds" :min="0" :step="300" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="ruleForm.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="ruleForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="onSaveRule">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listAlertRules,
  createAlertRule,
  updateAlertRule,
  deleteAlertRule,
  toggleAlertRule,
  listAlertHistory,
  resolveAlert,
} from '../../api'

const activeTab = ref('rules')

const typeLabels: Record<string, string> = {
  budget_threshold: '预算阈值',
  budget_exceeded: '预算超出',
  daily_spike: '单日消费突增',
  per_request_cost: '单次请求成本',
  platform_cost: '平台总成本',
  error_rate: '错误率过高',
  high_latency: '延迟过高',
}

const severityType = (s: string) => {
  if (s === 'critical') return 'danger'
  if (s === 'warning') return 'warning'
  return 'info'
}

const formatTime = (t: string) => {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}

// ---- Rules ----
const rules = ref<any[]>([])

const loadRules = async () => {
  const res = await listAlertRules(1, 100)
  rules.value = res.data.data || []
}

const onToggle = async (row: any) => {
  try {
    await toggleAlertRule(row.id)
    ElMessage.success(row.enabled ? '已启用' : '已禁用')
  } catch {
    row.enabled = !row.enabled
  }
}

const onDelete = async (row: any) => {
  await ElMessageBox.confirm(`确定删除规则「${row.name}」?`, '确认')
  await deleteAlertRule(row.id)
  ElMessage.success('已删除')
  loadRules()
}

// ---- Create / Edit ----
const showCreateDialog = ref(false)
const editingRule = ref<any>(null)

const defaultForm = () => ({
  name: '',
  type: 'budget_threshold',
  severity: 'warning',
  tenant_id: 0,
  condition: '{}',
  actions: '["notify_admin"]',
  channels: '{}',
  silence_seconds: 3600,
  description: '',
  enabled: true,
})

const ruleForm = reactive(defaultForm())

const onEdit = (row: any) => {
  editingRule.value = row
  Object.assign(ruleForm, {
    name: row.name,
    type: row.type,
    severity: row.severity,
    tenant_id: row.tenant_id,
    condition: typeof row.condition === 'string' ? row.condition : JSON.stringify(row.condition),
    actions: typeof row.actions === 'string' ? row.actions : JSON.stringify(row.actions),
    channels: typeof row.channels === 'string' ? row.channels : JSON.stringify(row.channels),
    silence_seconds: row.silence_seconds,
    description: row.description || '',
    enabled: row.enabled,
  })
  showCreateDialog.value = true
}

const onSaveRule = async () => {
  const payload = { ...ruleForm }
  if (editingRule.value) {
    await updateAlertRule(editingRule.value.id, payload)
    ElMessage.success('更新成功')
  } else {
    await createAlertRule(payload)
    ElMessage.success('创建成功')
  }
  showCreateDialog.value = false
  editingRule.value = null
  Object.assign(ruleForm, defaultForm())
  loadRules()
}

// ---- History ----
const historyRecords = ref<any[]>([])
const historyTotal = ref(0)
const historyPage = ref(1)
const historyFilters = reactive({ severity: '', type: '' })

const loadHistory = async () => {
  const res = await listAlertHistory({
    page: historyPage.value,
    page_size: 20,
    severity: historyFilters.severity || undefined,
    type: historyFilters.type || undefined,
  })
  historyRecords.value = res.data.data || []
  historyTotal.value = res.data.total || 0
}

const onResolve = async (row: any) => {
  await resolveAlert(row.id)
  ElMessage.success('已标记为解决')
  loadHistory()
}

onMounted(() => {
  loadRules()
  loadHistory()
})
</script>
