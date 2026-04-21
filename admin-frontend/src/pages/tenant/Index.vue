<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listTenants, createTenant, updateBudget } from '../../api'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const tenants = ref<Array<Record<string, unknown>>>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const fetchData = async () => {
  loading.value = true
  try {
    const { data } = await listTenants(page.value, pageSize.value)
    tenants.value = data.data || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(fetchData)

// 创建租户
const createDialog = ref(false)
const createForm = ref({ name: '', email: '', tier: 'free', rate_limit_rpm: 60 })

const handleCreate = async () => {
  await createTenant(createForm.value)
  ElMessage.success('租户创建成功')
  createDialog.value = false
  createForm.value = { name: '', email: '', tier: 'free', rate_limit_rpm: 60 }
  fetchData()
}

// 预算设置
const budgetDialog = ref(false)
const budgetTenantId = ref(0)
const budgetForm = ref({
  monthly_limit: 0,
  daily_limit: 0,
  per_request_max: 0,
  alert_threshold: 0.8,
  action_on_limit: 'reject',
  degrade_model: '',
})

const openBudget = (row: Record<string, unknown>) => {
  budgetTenantId.value = row.id as number
  budgetDialog.value = true
}

const handleBudget = async () => {
  await updateBudget(budgetTenantId.value, budgetForm.value)
  ElMessage.success('预算设置成功')
  budgetDialog.value = false
}
</script>

<template>
  <div>
    <div style="margin-bottom: 16px">
      <el-button type="primary" @click="createDialog = true">创建租户</el-button>
    </div>

    <el-table :data="tenants" v-loading="loading" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="email" label="邮箱" />
      <el-table-column prop="tier" label="等级" width="100" />
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'">{{ row.status === 1 ? '正常' : '停用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="rate_limit_rpm" label="RPM" width="80" />
      <el-table-column prop="route_strategy" label="路由策略" width="100" />
      <el-table-column label="操作" width="120">
        <template #default="{ row }">
          <el-button link type="primary" @click="openBudget(row)">预算</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-if="total > pageSize"
      style="margin-top: 16px; justify-content: flex-end"
      :current-page="page"
      :page-size="pageSize"
      :total="total"
      layout="total, prev, pager, next"
      @current-change="(p: number) => { page = p; fetchData() }"
    />

    <!-- 创建租户 -->
    <el-dialog v-model="createDialog" title="创建租户" width="480">
      <el-form :model="createForm" label-width="80px">
        <el-form-item label="名称"><el-input v-model="createForm.name" /></el-form-item>
        <el-form-item label="邮箱"><el-input v-model="createForm.email" /></el-form-item>
        <el-form-item label="等级">
          <el-select v-model="createForm.tier">
            <el-option label="Free" value="free" />
            <el-option label="Standard" value="standard" />
            <el-option label="VIP" value="vip" />
            <el-option label="Enterprise" value="enterprise" />
          </el-select>
        </el-form-item>
        <el-form-item label="RPM"><el-input-number v-model="createForm.rate_limit_rpm" :min="1" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 预算设置 -->
    <el-dialog v-model="budgetDialog" title="预算设置" width="500">
      <el-form :model="budgetForm" label-width="120px">
        <el-form-item label="月度预算 (¥)"><el-input-number v-model="budgetForm.monthly_limit" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="日预算 (¥)"><el-input-number v-model="budgetForm.daily_limit" :min="0" :precision="2" /></el-form-item>
        <el-form-item label="单次上限 (¥)"><el-input-number v-model="budgetForm.per_request_max" :min="0" :precision="4" /></el-form-item>
        <el-form-item label="告警阈值"><el-slider v-model="budgetForm.alert_threshold" :min="0" :max="1" :step="0.05" show-input /></el-form-item>
        <el-form-item label="超限动作">
          <el-select v-model="budgetForm.action_on_limit">
            <el-option label="拒绝请求" value="reject" />
            <el-option label="降级模型" value="degrade" />
            <el-option label="仅通知" value="notify" />
          </el-select>
        </el-form-item>
        <el-form-item label="降级模型" v-if="budgetForm.action_on_limit === 'degrade'">
          <el-input v-model="budgetForm.degrade_model" placeholder="gpt-4o-mini" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="budgetDialog = false">取消</el-button>
        <el-button type="primary" @click="handleBudget">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
