<script setup lang="ts">
import { ref } from 'vue'
import { billingSummary, billingUsage } from '../../api'

const activeTab = ref('summary')

// 账单汇总
const summaryLoading = ref(false)
const summaryData = ref<Array<Record<string, unknown>>>([])
const summaryTotal = ref(0)
const yearMonth = ref(new Date().toISOString().slice(0, 7))
const summaryPage = ref(1)

const fetchSummary = async () => {
  summaryLoading.value = true
  try {
    const { data } = await billingSummary({
      year_month: yearMonth.value,
      page: summaryPage.value,
      page_size: 20,
    })
    summaryData.value = data.data || []
    summaryTotal.value = data.total || 0
  } finally {
    summaryLoading.value = false
  }
}
fetchSummary()

// 用量明细
const usageLoading = ref(false)
const usageData = ref<Array<Record<string, unknown>>>([])
const usageTotal = ref(0)
const usagePage = ref(1)
const usageFilters = ref({ tenant_id: '', model: '', start: '', end: '' })

const fetchUsage = async () => {
  usageLoading.value = true
  try {
    const params: Record<string, unknown> = { page: usagePage.value, page_size: 50 }
    if (usageFilters.value.tenant_id) params.tenant_id = usageFilters.value.tenant_id
    if (usageFilters.value.model) params.model = usageFilters.value.model
    if (usageFilters.value.start) params.start = usageFilters.value.start
    if (usageFilters.value.end) params.end = usageFilters.value.end
    const { data } = await billingUsage(params)
    usageData.value = data.data || []
    usageTotal.value = data.total || 0
  } finally {
    usageLoading.value = false
  }
}
</script>

<template>
  <div>
    <el-tabs v-model="activeTab">
      <el-tab-pane label="账单汇总" name="summary">
        <div style="margin-bottom: 12px; display: flex; gap: 12px; align-items: center">
          <el-date-picker v-model="yearMonth" type="month" format="YYYY-MM" value-format="YYYY-MM" @change="fetchSummary" />
          <el-button @click="fetchSummary" :loading="summaryLoading">查询</el-button>
        </div>
        <el-table :data="summaryData" v-loading="summaryLoading" stripe>
          <el-table-column prop="tenant_id" label="租户 ID" width="90" />
          <el-table-column prop="model_id" label="模型" />
          <el-table-column prop="provider_id" label="供应商" width="100" />
          <el-table-column prop="total_requests" label="请求数" width="90" sortable />
          <el-table-column prop="total_input_tokens" label="输入 Tokens" width="120" />
          <el-table-column prop="total_output_tokens" label="输出 Tokens" width="120" />
          <el-table-column prop="total_cost" label="成本 (¥)" width="100">
            <template #default="{ row }">{{ Number(row.total_cost).toFixed(4) }}</template>
          </el-table-column>
          <el-table-column prop="total_revenue" label="收入 (¥)" width="100">
            <template #default="{ row }">{{ Number(row.total_revenue).toFixed(4) }}</template>
          </el-table-column>
          <el-table-column prop="profit" label="利润 (¥)" width="100">
            <template #default="{ row }">{{ Number(row.profit).toFixed(4) }}</template>
          </el-table-column>
        </el-table>
        <el-pagination
          v-if="summaryTotal > 20"
          style="margin-top: 12px; justify-content: flex-end"
          :current-page="summaryPage"
          :page-size="20"
          :total="summaryTotal"
          layout="total, prev, pager, next"
          @current-change="(p: number) => { summaryPage = p; fetchSummary() }"
        />
      </el-tab-pane>

      <el-tab-pane label="用量明细" name="usage">
        <div style="margin-bottom: 12px; display: flex; gap: 12px; align-items: center; flex-wrap: wrap">
          <el-input v-model="usageFilters.tenant_id" placeholder="租户 ID" style="width: 120px" />
          <el-input v-model="usageFilters.model" placeholder="模型" style="width: 180px" />
          <el-date-picker v-model="usageFilters.start" type="date" placeholder="开始日期" value-format="YYYY-MM-DD" />
          <el-date-picker v-model="usageFilters.end" type="date" placeholder="结束日期" value-format="YYYY-MM-DD" />
          <el-button type="primary" @click="fetchUsage" :loading="usageLoading">查询</el-button>
        </div>
        <el-table :data="usageData" v-loading="usageLoading" stripe size="small">
          <el-table-column prop="tenant_id" label="租户" width="70" />
          <el-table-column prop="model_requested" label="请求模型" width="140" />
          <el-table-column prop="model_actual" label="实际模型" width="140" />
          <el-table-column prop="provider_id" label="供应商" width="90" />
          <el-table-column prop="input_tokens" label="输入" width="70" />
          <el-table-column prop="output_tokens" label="输出" width="70" />
          <el-table-column prop="cost" label="成本" width="80">
            <template #default="{ row }">{{ Number(row.cost).toFixed(4) }}</template>
          </el-table-column>
          <el-table-column prop="total_latency_ms" label="延迟(ms)" width="80" />
          <el-table-column prop="status_code" label="状态码" width="70" />
          <el-table-column prop="is_fallback" label="Fallback" width="80">
            <template #default="{ row }">
              <el-tag v-if="row.is_fallback" type="warning" size="small">是</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="时间" width="170" />
        </el-table>
        <el-pagination
          v-if="usageTotal > 50"
          style="margin-top: 12px; justify-content: flex-end"
          :current-page="usagePage"
          :page-size="50"
          :total="usageTotal"
          layout="total, prev, pager, next"
          @current-change="(p: number) => { usagePage = p; fetchUsage() }"
        />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>
