<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h3>Webhook 配置</h3>
      <el-button type="primary" @click="showCreate">新建 Webhook</el-button>
    </div>

    <el-table :data="webhooks" border stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="名称" min-width="120" />
      <el-table-column prop="url" label="URL" min-width="240" show-overflow-tooltip />
      <el-table-column prop="events" label="事件类型" width="120" />
      <el-table-column prop="enabled" label="启用" width="70">
        <template #default="{ row }">{{ row.enabled ? '✅' : '❌' }}</template>
      </el-table-column>
      <el-table-column prop="failure_count" label="失败数" width="80" />
      <el-table-column prop="last_triggered" label="上次触发" width="160" />
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-button size="small" @click="editWebhook(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑' : '新建'" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="URL"><el-input v-model="form.url" placeholder="https://hooks.example.com/..." /></el-form-item>
        <el-form-item label="事件"><el-input v-model="form.events" placeholder="alert,billing,error" /></el-form-item>
        <el-form-item label="Secret"><el-input v-model="form.secret" placeholder="HMAC 签名密钥 (可选)" /></el-form-item>
        <el-form-item label="启用"><el-switch v-model="form.enabled" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listWebhooks, createWebhook, updateWebhook, deleteWebhook } from '../../api'

const webhooks = ref<any[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const form = ref({ name: '', url: '', events: 'alert', secret: '', enabled: true })

const fetchWebhooks = async () => {
  const { data } = await listWebhooks()
  webhooks.value = data.data || []
}

const showCreate = () => {
  isEdit.value = false
  form.value = { name: '', url: '', events: 'alert', secret: '', enabled: true }
  dialogVisible.value = true
}

const editWebhook = (row: any) => {
  isEdit.value = true
  editId.value = row.id
  form.value = { ...row }
  dialogVisible.value = true
}

const submitForm = async () => {
  if (isEdit.value) {
    await updateWebhook(editId.value, form.value)
    ElMessage.success('更新成功')
  } else {
    await createWebhook(form.value)
    ElMessage.success('创建成功')
  }
  dialogVisible.value = false
  fetchWebhooks()
}

const handleDelete = async (id: number) => {
  await ElMessageBox.confirm('确定删除？', '提示', { type: 'warning' })
  await deleteWebhook(id)
  ElMessage.success('已删除')
  fetchWebhooks()
}

onMounted(fetchWebhooks)
</script>
