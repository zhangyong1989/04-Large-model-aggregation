<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h3>内容安全过滤规则</h3>
      <el-button type="primary" @click="showCreate">新建规则</el-button>
    </div>

    <el-table :data="rules" border stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column prop="rule_type" label="类型" width="90">
        <template #default="{ row }">
          <el-tag :type="row.rule_type === 'regex' ? 'warning' : 'info'" size="small">{{ row.rule_type }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="pattern" label="匹配模式" min-width="200" show-overflow-tooltip />
      <el-table-column prop="action" label="动作" width="80">
        <template #default="{ row }">
          <el-tag :type="row.action === 'block' ? 'danger' : row.action === 'warn' ? 'warning' : 'info'" size="small">{{ row.action }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="severity" label="严重度" width="90" />
      <el-table-column prop="enabled" label="启用" width="70">
        <template #default="{ row }">{{ row.enabled ? '✅' : '❌' }}</template>
      </el-table-column>
      <el-table-column prop="hit_count" label="命中数" width="80" />
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-button size="small" @click="editRule(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑规则' : '新建规则'" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.rule_type">
            <el-option label="关键词" value="keyword" />
            <el-option label="正则" value="regex" />
          </el-select>
        </el-form-item>
        <el-form-item label="模式"><el-input v-model="form.pattern" type="textarea" /></el-form-item>
        <el-form-item label="动作">
          <el-select v-model="form.action">
            <el-option label="拦截" value="block" />
            <el-option label="记录" value="log" />
            <el-option label="警告" value="warn" />
          </el-select>
        </el-form-item>
        <el-form-item label="严重度">
          <el-select v-model="form.severity">
            <el-option label="低" value="low" />
            <el-option label="中" value="medium" />
            <el-option label="高" value="high" />
            <el-option label="严重" value="critical" />
          </el-select>
        </el-form-item>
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
import { listContentFilters, createContentFilter, updateContentFilter, deleteContentFilter } from '../../api'

const rules = ref<any[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const form = ref({ name: '', rule_type: 'keyword', pattern: '', action: 'block', severity: 'medium', enabled: true })

const fetchRules = async () => {
  const { data } = await listContentFilters()
  rules.value = data.data || []
}

const showCreate = () => {
  isEdit.value = false
  form.value = { name: '', rule_type: 'keyword', pattern: '', action: 'block', severity: 'medium', enabled: true }
  dialogVisible.value = true
}

const editRule = (row: any) => {
  isEdit.value = true
  editId.value = row.id
  form.value = { ...row }
  dialogVisible.value = true
}

const submitForm = async () => {
  if (isEdit.value) {
    await updateContentFilter(editId.value, form.value)
    ElMessage.success('更新成功')
  } else {
    await createContentFilter(form.value)
    ElMessage.success('创建成功')
  }
  dialogVisible.value = false
  fetchRules()
}

const handleDelete = async (id: number) => {
  await ElMessageBox.confirm('确定删除？', '提示', { type: 'warning' })
  await deleteContentFilter(id)
  ElMessage.success('已删除')
  fetchRules()
}

onMounted(fetchRules)
</script>
