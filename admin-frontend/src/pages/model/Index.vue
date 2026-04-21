<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listModels, createModel, updateModel } from '../../api'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const models = ref<Array<Record<string, unknown>>>([])

const fetchData = async () => {
  loading.value = true
  try {
    const { data } = await listModels()
    models.value = data.data || []
  } finally {
    loading.value = false
  }
}
onMounted(fetchData)

// 注册模型
const createDialog = ref(false)
const form = ref({
  id: '',
  provider_id: '',
  display_name: '',
  category: 'chat',
  context_window: 128000,
  max_output: 8192,
  input_price: 0,
  output_price: 0,
  capabilities: '{}',
  quality_score: 0.8,
})

const handleCreate = async () => {
  await createModel(form.value)
  ElMessage.success('模型注册成功')
  createDialog.value = false
  fetchData()
}

// 编辑
const editDialog = ref(false)
const editForm = ref<Record<string, unknown>>({})

const openEdit = (row: Record<string, unknown>) => {
  editForm.value = { ...row }
  editDialog.value = true
}

const handleUpdate = async () => {
  const id = editForm.value.id as string
  await updateModel(id, {
    input_price: editForm.value.input_price,
    output_price: editForm.value.output_price,
    quality_score: editForm.value.quality_score,
    status: editForm.value.status,
  })
  ElMessage.success('已更新')
  editDialog.value = false
  fetchData()
}
</script>

<template>
  <div>
    <div style="margin-bottom: 16px">
      <el-button type="primary" @click="createDialog = true">注册模型</el-button>
    </div>

    <el-table :data="models" v-loading="loading" stripe>
      <el-table-column prop="id" label="模型 ID" width="200" />
      <el-table-column prop="provider_id" label="供应商" width="100" />
      <el-table-column prop="category" label="类型" width="80" />
      <el-table-column prop="context_window" label="上下文" width="100">
        <template #default="{ row }">{{ (row.context_window / 1000).toFixed(0) }}K</template>
      </el-table-column>
      <el-table-column prop="input_price" label="输入价 (¥/1K)" width="120">
        <template #default="{ row }">{{ Number(row.input_price).toFixed(6) }}</template>
      </el-table-column>
      <el-table-column prop="output_price" label="输出价 (¥/1K)" width="120">
        <template #default="{ row }">{{ Number(row.output_price).toFixed(6) }}</template>
      </el-table-column>
      <el-table-column prop="quality_score" label="质量分" width="80" />
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="80">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 注册模型 -->
    <el-dialog v-model="createDialog" title="注册模型" width="560">
      <el-form :model="form" label-width="120px">
        <el-form-item label="模型 ID"><el-input v-model="form.id" placeholder="gpt-4o" /></el-form-item>
        <el-form-item label="供应商 ID"><el-input v-model="form.provider_id" placeholder="openai" /></el-form-item>
        <el-form-item label="显示名称"><el-input v-model="form.display_name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.category">
            <el-option label="Chat" value="chat" />
            <el-option label="Embedding" value="embedding" />
            <el-option label="Image" value="image" />
          </el-select>
        </el-form-item>
        <el-form-item label="上下文长度"><el-input-number v-model="form.context_window" :min="1024" :step="1024" /></el-form-item>
        <el-form-item label="最大输出"><el-input-number v-model="form.max_output" :min="256" /></el-form-item>
        <el-form-item label="输入价 (¥/1K)"><el-input-number v-model="form.input_price" :min="0" :precision="6" :step="0.001" /></el-form-item>
        <el-form-item label="输出价 (¥/1K)"><el-input-number v-model="form.output_price" :min="0" :precision="6" :step="0.001" /></el-form-item>
        <el-form-item label="质量分"><el-slider v-model="form.quality_score" :min="0" :max="1" :step="0.05" show-input /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">注册</el-button>
      </template>
    </el-dialog>

    <!-- 编辑模型 -->
    <el-dialog v-model="editDialog" title="编辑模型" width="480">
      <el-form :model="editForm" label-width="120px">
        <el-form-item label="模型 ID"><el-input :model-value="editForm.id as string" disabled /></el-form-item>
        <el-form-item label="输入价 (¥/1K)"><el-input-number v-model="(editForm.input_price as number)" :min="0" :precision="6" :step="0.001" /></el-form-item>
        <el-form-item label="输出价 (¥/1K)"><el-input-number v-model="(editForm.output_price as number)" :min="0" :precision="6" :step="0.001" /></el-form-item>
        <el-form-item label="质量分"><el-input-number v-model="(editForm.quality_score as number)" :min="0" :max="1" :precision="2" :step="0.05" /></el-form-item>
        <el-form-item label="状态">
          <el-select v-model="editForm.status">
            <el-option :label="'启用'" :value="1" />
            <el-option :label="'禁用'" :value="0" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
