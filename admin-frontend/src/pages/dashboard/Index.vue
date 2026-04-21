<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { dashboardMetrics } from '../../api'

const loading = ref(true)
const yearMonth = ref(new Date().toISOString().slice(0, 7))
const summary = ref<Record<string, number>>({})
const topModels = ref<Array<Record<string, unknown>>>([])

const fetchData = async () => {
  loading.value = true
  try {
    const { data } = await dashboardMetrics(yearMonth.value)
    summary.value = data.summary || {}
    topModels.value = data.top_models || []
  } finally {
    loading.value = false
  }
}

onMounted(fetchData)

const cards = [
  { key: 'total_requests', label: '总请求数', icon: 'DataLine', color: '#409eff' },
  { key: 'total_input_tokens', label: '输入 Tokens', icon: 'Upload', color: '#67c23a' },
  { key: 'total_output_tokens', label: '输出 Tokens', icon: 'Download', color: '#e6a23c' },
  { key: 'total_cost', label: '总成本 (¥)', icon: 'Money', color: '#f56c6c' },
  { key: 'total_revenue', label: '总收入 (¥)', icon: 'Wallet', color: '#409eff' },
  { key: 'total_profit', label: '利润 (¥)', icon: 'TrendCharts', color: '#67c23a' },
]

const fmt = (val: number | undefined, key: string) => {
  if (val == null) return '0'
  if (key.includes('cost') || key.includes('revenue') || key.includes('profit'))
    return val.toFixed(4)
  return val.toLocaleString()
}
</script>

<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; align-items: center; gap: 12px">
      <el-date-picker
        v-model="yearMonth"
        type="month"
        format="YYYY-MM"
        value-format="YYYY-MM"
        placeholder="选择月份"
        @change="fetchData"
      />
      <el-button :icon="'Refresh'" @click="fetchData" :loading="loading">刷新</el-button>
    </div>

    <el-row :gutter="16" style="margin-bottom: 20px">
      <el-col :span="4" v-for="card in cards" :key="card.key">
        <el-card shadow="hover">
          <div style="text-align: center">
            <el-icon :size="28" :color="card.color"><component :is="card.icon" /></el-icon>
            <div style="font-size: 24px; font-weight: 600; margin: 8px 0">
              {{ fmt(summary[card.key], card.key) }}
            </div>
            <div style="color: #999; font-size: 13px">{{ card.label }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card>
      <template #header>
        <span style="font-weight: 600">模型用量排行 Top 10</span>
      </template>
      <el-table :data="topModels" stripe v-loading="loading">
        <el-table-column prop="model_id" label="模型" />
        <el-table-column prop="provider_id" label="供应商" />
        <el-table-column prop="total_requests" label="请求数" sortable />
        <el-table-column prop="total_cost" label="成本 (¥)" sortable>
          <template #default="{ row }">{{ Number(row.total_cost).toFixed(4) }}</template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>
