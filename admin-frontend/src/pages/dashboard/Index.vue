<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { dashboardRealtime, dashboardTrend, providersHealth, recentAlerts, dashboardMetrics } from '../../api'
import StatCard from '../../components/StatCard.vue'
import StatusTag from '../../components/StatusTag.vue'

const loading = ref(true)
const yearMonth = ref(new Date().toISOString().slice(0, 7))

// Summary data
const summary = ref<Record<string, number>>({})
const trends = ref<Record<string, number>>({})
const topModels = ref<Array<Record<string, unknown>>>([])
const providers = ref<Array<Record<string, unknown>>>([])
const alerts = ref<Array<Record<string, unknown>>>([])
const trendData = ref<Array<Record<string, unknown>>>([])

// Time range for trend chart
const trendDays = ref(7)

async function fetchAll() {
  loading.value = true
  try {
    const [realtimeRes, trendRes, healthRes, alertRes, metricsRes] = await Promise.allSettled([
      dashboardRealtime(),
      dashboardTrend(trendDays.value),
      providersHealth(),
      recentAlerts(5),
      dashboardMetrics(yearMonth.value),
    ])

    if (realtimeRes.status === 'fulfilled') {
      summary.value = realtimeRes.value.data.summary || {}
      trends.value = realtimeRes.value.data.trends || {}
    }
    if (trendRes.status === 'fulfilled') {
      trendData.value = trendRes.value.data.data || []
    }
    if (healthRes.status === 'fulfilled') {
      providers.value = healthRes.value.data.data || []
    }
    if (alertRes.status === 'fulfilled') {
      alerts.value = alertRes.value.data.data || []
    }
    if (metricsRes.status === 'fulfilled') {
      topModels.value = metricsRes.value.data.top_models || []
    }
  } finally {
    loading.value = false
  }
}

onMounted(fetchAll)

const fmt = (val: number | undefined, isCurrency = false) => {
  if (val == null) return '0'
  if (isCurrency) return val.toFixed(2)
  if (val >= 1000000) return (val / 1000000).toFixed(1) + 'M'
  if (val >= 1000) return (val / 1000).toFixed(1) + 'K'
  return val.toLocaleString()
}

const healthyCount = computed(() => providers.value.filter((p: Record<string, unknown>) => p.health_status === 'healthy' && p.status === 1).length)
const totalProviders = computed(() => providers.value.filter((p: Record<string, unknown>) => p.status === 1).length)
</script>

<template>
  <div class="dashboard" v-loading="loading">
    <!-- Header -->
    <div class="dashboard-header">
      <div>
        <h2 class="dashboard-title">仪表板</h2>
        <p class="dashboard-subtitle">实时监控平台运行状况</p>
      </div>
      <div class="dashboard-actions">
        <el-date-picker
          v-model="yearMonth"
          type="month"
          format="YYYY-MM"
          value-format="YYYY-MM"
          placeholder="选择月份"
          size="default"
          @change="fetchAll"
        />
        <el-button :icon="'Refresh'" @click="fetchAll" :loading="loading">刷新</el-button>
      </div>
    </div>

    <!-- Stat Cards -->
    <div class="stat-grid">
      <StatCard
        :value="fmt(summary.total_requests)"
        label="总请求数"
        icon="DataLine"
        color="var(--color-primary)"
        :trend="trends.requests"
      />
      <StatCard
        :value="fmt((summary.total_input_tokens || 0) + (summary.total_output_tokens || 0))"
        label="Token 用量"
        icon="Connection"
        color="#8b5cf6"
        :trend="trends.tokens"
      />
      <StatCard
        :value="fmt(summary.total_cost, true)"
        label="总成本"
        icon="Money"
        color="var(--color-danger)"
        prefix="¥"
        :trend="trends.cost"
      />
      <StatCard
        :value="fmt(summary.total_revenue, true)"
        label="总收入"
        icon="Wallet"
        color="var(--color-success)"
        prefix="¥"
        :trend="trends.revenue"
      />
    </div>

    <!-- Middle Section: Trend + Provider Health -->
    <div class="mid-grid">
      <!-- Trend Chart (simple table-based since no ECharts yet) -->
      <div class="panel">
        <div class="panel-header">
          <span class="panel-title">📈 请求趋势</span>
          <el-radio-group v-model="trendDays" size="small" @change="fetchAll">
            <el-radio-button :value="7">7天</el-radio-button>
            <el-radio-button :value="14">14天</el-radio-button>
            <el-radio-button :value="30">30天</el-radio-button>
          </el-radio-group>
        </div>
        <div class="trend-chart">
          <div v-if="trendData.length === 0" class="trend-empty">暂无趋势数据</div>
          <div v-else class="trend-bars">
            <div
              v-for="(item, idx) in trendData"
              :key="idx"
              class="trend-bar-group"
            >
              <div
                class="trend-bar"
                :style="{
                  height: Math.max(4, ((item.total_requests as number) / Math.max(...trendData.map((d: Record<string, unknown>) => d.total_requests as number), 1)) * 120) + 'px'
                }"
              >
                <span class="trend-bar-tooltip">{{ (item.total_requests as number).toLocaleString() }}</span>
              </div>
              <span class="trend-date">{{ (item.date as string).slice(5) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Provider Health -->
      <div class="panel">
        <div class="panel-header">
          <span class="panel-title">⚡ 供应商状态</span>
          <span class="health-summary">{{ healthyCount }}/{{ totalProviders }} 健康</span>
        </div>
        <div class="provider-list">
          <div v-if="providers.length === 0" class="trend-empty">暂无供应商</div>
          <div
            v-for="p in providers"
            :key="(p.id as string)"
            class="provider-card"
          >
            <div class="provider-info">
              <span class="provider-name">{{ p.name }}</span>
              <span class="provider-url">{{ p.base_url }}</span>
            </div>
            <StatusTag :status="(p.status as number) === 1 ? (p.health_status as string) : 'disabled'" />
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom Section: Top Models + Recent Alerts -->
    <div class="bottom-grid">
      <!-- Top Models -->
      <div class="panel">
        <div class="panel-header">
          <span class="panel-title">🏆 模型用量排行</span>
        </div>
        <el-table :data="topModels" stripe size="small" class="clean-table">
          <el-table-column prop="model_id" label="模型" />
          <el-table-column prop="provider_id" label="供应商" width="120" />
          <el-table-column prop="total_requests" label="请求数" width="100" sortable>
            <template #default="{ row }">{{ Number(row.total_requests).toLocaleString() }}</template>
          </el-table-column>
          <el-table-column prop="total_cost" label="成本" width="100" sortable>
            <template #default="{ row }">¥{{ Number(row.total_cost).toFixed(2) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <!-- Recent Alerts -->
      <div class="panel">
        <div class="panel-header">
          <span class="panel-title">🔔 最近告警</span>
          <el-button text type="primary" size="small" @click="$router.push('/alerts')">查看全部</el-button>
        </div>
        <div v-if="alerts.length === 0" class="trend-empty" style="padding: 32px">暂无告警记录</div>
        <div v-else class="alert-list">
          <div v-for="alert in alerts" :key="(alert.id as number)" class="alert-item">
            <div class="alert-left">
              <StatusTag :status="(alert.severity as string) || 'info'" />
              <span class="alert-msg">{{ alert.message }}</span>
            </div>
            <span class="alert-time">{{ new Date(alert.created_at as string).toLocaleString() }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dashboard {
  max-width: 1200px;
  margin: 0 auto;
}

.dashboard-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}

.dashboard-title {
  font-size: 24px;
  font-weight: 700;
  color: var(--color-text);
  margin-bottom: 4px;
}

.dashboard-subtitle {
  font-size: 14px;
  color: var(--color-text-secondary);
}

.dashboard-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

/* Stat Grid */
.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 20px;
}

@media (max-width: 1024px) {
  .stat-grid { grid-template-columns: repeat(2, 1fr); }
}

@media (max-width: 640px) {
  .stat-grid { grid-template-columns: 1fr; }
}

/* Panel */
.panel {
  background: var(--color-card);
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid var(--color-border);
}

.panel-title {
  font-weight: 600;
  font-size: 14px;
  color: var(--color-text);
}

/* Mid Grid */
.mid-grid {
  display: grid;
  grid-template-columns: 1.5fr 1fr;
  gap: 16px;
  margin-bottom: 20px;
}

@media (max-width: 900px) {
  .mid-grid { grid-template-columns: 1fr; }
}

/* Trend Chart */
.trend-chart {
  padding: 20px;
  min-height: 180px;
  display: flex;
  align-items: flex-end;
}

.trend-bars {
  display: flex;
  align-items: flex-end;
  gap: 6px;
  width: 100%;
  height: 140px;
}

.trend-bar-group {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}

.trend-bar {
  width: 100%;
  max-width: 32px;
  background: linear-gradient(180deg, var(--color-primary), #a5b4fc);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  position: relative;
  transition: height 0.3s ease;
  cursor: pointer;
}

.trend-bar:hover {
  opacity: 0.85;
}

.trend-bar-tooltip {
  display: none;
  position: absolute;
  top: -28px;
  left: 50%;
  transform: translateX(-50%);
  background: var(--color-text);
  color: #fff;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  white-space: nowrap;
}

.trend-bar:hover .trend-bar-tooltip {
  display: block;
}

.trend-date {
  font-size: 11px;
  color: var(--color-text-placeholder);
}

.trend-empty {
  color: var(--color-text-placeholder);
  text-align: center;
  width: 100%;
  padding: 40px 0;
  font-size: 14px;
}

/* Provider List */
.provider-list {
  padding: 12px 16px;
}

.provider-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  transition: background 0.15s;
}

.provider-card:hover {
  background: var(--color-bg);
}

.provider-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.provider-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--color-text);
}

.provider-url {
  font-size: 12px;
  color: var(--color-text-placeholder);
}

.health-summary {
  font-size: 13px;
  color: var(--color-success);
  font-weight: 500;
}

/* Bottom Grid */
.bottom-grid {
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  gap: 16px;
}

@media (max-width: 900px) {
  .bottom-grid { grid-template-columns: 1fr; }
}

.clean-table {
  --el-table-border-color: transparent;
}

/* Alert List */
.alert-list {
  padding: 8px 16px;
}

.alert-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 0;
  border-bottom: 1px solid var(--color-border);
}

.alert-item:last-child {
  border-bottom: none;
}

.alert-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.alert-msg {
  font-size: 13px;
  color: var(--color-text);
}

.alert-time {
  font-size: 12px;
  color: var(--color-text-placeholder);
  white-space: nowrap;
}
</style>
