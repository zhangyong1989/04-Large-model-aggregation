<script setup lang="ts">
const props = defineProps<{
  status: string | number | boolean
  map?: Record<string, { label: string; type: string }>
}>()

const defaultMap: Record<string, { label: string; type: string }> = {
  '1': { label: '启用', type: 'success' },
  '0': { label: '停用', type: 'danger' },
  'true': { label: '启用', type: 'success' },
  'false': { label: '停用', type: 'danger' },
  'enabled': { label: '启用', type: 'success' },
  'disabled': { label: '停用', type: 'danger' },
  'active': { label: '活跃', type: 'success' },
  'inactive': { label: '未激活', type: 'info' },
  'healthy': { label: '健康', type: 'success' },
  'unhealthy': { label: '异常', type: 'danger' },
  'degraded': { label: '降级', type: 'warning' },
  'running': { label: '运行中', type: 'success' },
  'stopped': { label: '已停止', type: 'info' },
  'draft': { label: '草稿', type: 'info' },
  'completed': { label: '已完成', type: 'success' },
  'pending': { label: '待处理', type: 'warning' },
  'resolved': { label: '已解决', type: 'success' },
  'fired': { label: '触发', type: 'danger' },
  'critical': { label: '严重', type: 'danger' },
  'warning': { label: '警告', type: 'warning' },
  'info': { label: '信息', type: '' },
}

const statusKey = String(props.status)
const merged = { ...defaultMap, ...(props.map || {}) }
const entry = merged[statusKey] || { label: statusKey, type: 'info' }
</script>

<template>
  <el-tag
    :type="(entry.type as any) || undefined"
    size="small"
    effect="light"
    round
    disable-transitions
  >
    {{ entry.label }}
  </el-tag>
</template>
