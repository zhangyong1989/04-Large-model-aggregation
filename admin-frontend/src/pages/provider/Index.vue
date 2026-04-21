<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listProviders, createProvider, updateProviderStatus } from '../../api'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const providers = ref<Array<Record<string, unknown>>>([])

const fetchData = async () => {
  loading.value = true
  try {
    const { data } = await listProviders()
    providers.value = data.data || []
  } finally {
    loading.value = false
  }
}
onMounted(fetchData)

// 创建
const createDialog = ref(false)
const form = ref({
  id: '',
  name: '',
  base_url: '',
  auth_config: '{"api_key":""}',
  openai_compat: true,
  priority: 100,
})

const handleCreate = async () => {
  await createProvider(form.value)
  ElMessage.success('供应商创建成功')
  createDialog.value = false
  form.value = { id: '', name: '', base_url: '', auth_config: '{"api_key":""}', openai_compat: true, priority: 100 }
  fetchData()
}

// 启停
const toggleStatus = async (row: Record<string, unknown>) => {
  const newStatus = row.status === 1 ? 0 : 1
  await updateProviderStatus(row.id as string, newStatus)
  ElMessage.success(newStatus === 1 ? '已启用' : '已禁用')
  fetchData()
}
</script>

<template>
  <div>
    <div style="margin-bottom: 16px">
      <el-button type="primary" @click="createDialog = true">新增供应商</el-button>
    </div>

    <el-table :data="providers" v-loading="loading" stripe>
      <el-table-column prop="id" label="ID" width="120" />
      <el-table-column prop="name" label="名称" width="140" />
      <el-table-column prop="base_url" label="Base URL" />
      <el-table-column prop="openai_compat" label="OpenAI 兼容" width="110">
        <template #default="{ row }">
          <el-tag :type="row.openai_compat ? 'success' : 'info'" size="small">{{ row.openai_compat ? '是' : '否' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="priority" label="优先级" width="80" />
      <el-table-column prop="health_status" label="健康状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.health_status === 'healthy' ? 'success' : 'warning'" size="small">{{ row.health_status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-switch :model-value="row.status === 1" @change="toggleStatus(row)" />
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createDialog" title="新增供应商" width="560">
      <el-form :model="form" label-width="110px">
        <el-form-item label="ID"><el-input v-model="form.id" placeholder="openai / deepseek" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="Base URL"><el-input v-model="form.base_url" placeholder="https://api.openai.com" /></el-form-item>
        <el-form-item label="认证配置">
          <el-input v-model="form.auth_config" type="textarea" :rows="3" placeholder='{"api_key":"sk-xxx"}' />
        </el-form-item>
        <el-form-item label="OpenAI 兼容"><el-switch v-model="form.openai_compat" /></el-form-item>
        <el-form-item label="优先级"><el-input-number v-model="form.priority" :min="1" :max="1000" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>
