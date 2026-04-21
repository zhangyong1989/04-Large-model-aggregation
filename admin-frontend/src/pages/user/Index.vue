<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h3>用户管理</h3>
      <el-button type="primary" @click="showCreate">新建用户</el-button>
    </div>

    <el-table :data="users" border stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="username" label="用户名" width="120" />
      <el-table-column prop="display_name" label="显示名" min-width="120" />
      <el-table-column prop="role" label="角色" width="120">
        <template #default="{ row }">
          <el-tag :type="roleType(row.role)" size="small">{{ roleLabel(row.role) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">{{ row.status === 1 ? '✅ 启用' : '❌ 停用' }}</template>
      </el-table-column>
      <el-table-column prop="last_login_at" label="最后登录" width="160" />
      <el-table-column label="操作" width="180">
        <template #default="{ row }">
          <el-button size="small" @click="editUser(row)">编辑</el-button>
          <el-button size="small" :type="row.status === 1 ? 'warning' : 'success'" @click="toggleStatus(row)">
            {{ row.status === 1 ? '停用' : '启用' }}
          </el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)" :disabled="row.role === 'super_admin'">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '新建用户'" width="450px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名"><el-input v-model="form.username" :disabled="isEdit" /></el-form-item>
        <el-form-item label="密码"><el-input v-model="form.password" type="password" :placeholder="isEdit ? '留空不修改' : ''" /></el-form-item>
        <el-form-item label="显示名"><el-input v-model="form.display_name" /></el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role">
            <el-option label="超级管理员" value="super_admin" />
            <el-option label="管理员" value="admin" />
            <el-option label="操作员" value="operator" />
            <el-option label="只读" value="viewer" />
          </el-select>
        </el-form-item>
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
import { listAdminUsers, createAdminUser, updateAdminUser, deleteAdminUser } from '../../api'

const users = ref<any[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const form = ref({ username: '', password: '', display_name: '', role: 'viewer' })

const roleType = (r: string) => {
  const m: Record<string, string> = { super_admin: 'danger', admin: 'warning', operator: '', viewer: 'info' }
  return m[r] || 'info'
}
const roleLabel = (r: string) => {
  const m: Record<string, string> = { super_admin: '超管', admin: '管理员', operator: '操作员', viewer: '只读' }
  return m[r] || r
}

const fetchUsers = async () => {
  const { data } = await listAdminUsers()
  users.value = data.data || []
}

const showCreate = () => {
  isEdit.value = false
  form.value = { username: '', password: '', display_name: '', role: 'viewer' }
  dialogVisible.value = true
}

const editUser = (row: any) => {
  isEdit.value = true
  editId.value = row.id
  form.value = { username: row.username, password: '', display_name: row.display_name, role: row.role }
  dialogVisible.value = true
}

const submitForm = async () => {
  const payload: any = { ...form.value }
  if (isEdit.value && !payload.password) delete payload.password
  if (isEdit.value) {
    await updateAdminUser(editId.value, payload)
    ElMessage.success('更新成功')
  } else {
    await createAdminUser(payload)
    ElMessage.success('创建成功')
  }
  dialogVisible.value = false
  fetchUsers()
}

const toggleStatus = async (row: any) => {
  await updateAdminUser(row.id, { status: row.status === 1 ? 0 : 1 })
  ElMessage.success('状态已更新')
  fetchUsers()
}

const handleDelete = async (id: number) => {
  await ElMessageBox.confirm('确定删除？', '提示', { type: 'warning' })
  await deleteAdminUser(id)
  ElMessage.success('已删除')
  fetchUsers()
}

onMounted(fetchUsers)
</script>
