<script setup lang="ts">
import { ref, watch } from 'vue'
import { listTenants, listKeys, createKey, revokeKey } from '../../api'
import { ElMessage, ElMessageBox } from 'element-plus'

const tenants = ref<Array<Record<string, unknown>>>([])
const selectedTenantId = ref<number | null>(null)
const keys = ref<Array<Record<string, unknown>>>([])
const loading = ref(false)
const newKeyResult = ref<Record<string, unknown> | null>(null)

const fetchTenants = async () => {
  const { data } = await listTenants(1, 100)
  tenants.value = data.data || []
}
fetchTenants()

const fetchKeys = async () => {
  if (!selectedTenantId.value) return
  loading.value = true
  try {
    const { data } = await listKeys(selectedTenantId.value)
    keys.value = data.data || []
  } finally {
    loading.value = false
  }
}

watch(selectedTenantId, fetchKeys)

// 创建 Key
const createDialog = ref(false)
const createForm = ref({ name: '', rate_limit_rpm: 60 })

const handleCreate = async () => {
  if (!selectedTenantId.value) return
  const { data } = await createKey(selectedTenantId.value, createForm.value)
  newKeyResult.value = data
  ElMessage.success('API Key 创建成功')
  createDialog.value = false
  createForm.value = { name: '', rate_limit_rpm: 60 }
  fetchKeys()
}

// 吊销 Key
const handleRevoke = async (keyId: number) => {
  if (!selectedTenantId.value) return
  await ElMessageBox.confirm('确定吊销该 API Key？此操作不可撤回。', '确认吊销', { type: 'warning' })
  await revokeKey(selectedTenantId.value, keyId)
  ElMessage.success('已吊销')
  fetchKeys()
}
</script>

<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; gap: 12px; align-items: center">
      <el-select v-model="selectedTenantId" placeholder="选择租户" filterable style="width: 260px">
        <el-option v-for="t in tenants" :key="t.id" :label="`${t.name} (ID: ${t.id})`" :value="t.id as number" />
      </el-select>
      <el-button type="primary" @click="createDialog = true" :disabled="!selectedTenantId">创建 Key</el-button>
    </div>

    <!-- 新建 Key 显示 -->
    <el-alert v-if="newKeyResult" type="success" :closable="true" @close="newKeyResult = null" style="margin-bottom: 16px">
      <template #title>
        <span>新 Key 已创建，请妥善保存（仅显示一次）：</span>
        <code style="user-select: all; background: #f5f5f5; padding: 2px 8px; border-radius: 4px; font-size: 13px">{{ newKeyResult.key }}</code>
      </template>
    </el-alert>

    <el-table :data="keys" v-loading="loading" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="key_prefix" label="Key 前缀" width="120" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="rate_limit_rpm" label="RPM" width="80" />
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">{{ row.status === 1 ? '启用' : '已吊销' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="last_used_at" label="最后使用" width="180" />
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button link type="danger" @click="handleRevoke(row.id)" :disabled="row.status !== 1">吊销</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createDialog" title="创建 API Key" width="420">
      <el-form :model="createForm" label-width="80px">
        <el-form-item label="名称"><el-input v-model="createForm.name" placeholder="可选，用于标识" /></el-form-item>
        <el-form-item label="RPM"><el-input-number v-model="createForm.rate_limit_rpm" :min="1" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>
