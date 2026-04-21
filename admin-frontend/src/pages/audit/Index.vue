<template>
  <div>
    <h3 style="margin-bottom: 16px">审计日志</h3>

    <div style="margin-bottom: 16px; display: flex; gap: 12px">
      <el-select v-model="filters.action" placeholder="动作筛选" clearable style="width: 160px" @change="fetchLogs">
        <el-option label="登录" value="login" />
        <el-option label="创建用户" value="create_user" />
        <el-option label="更新用户" value="update_user" />
        <el-option label="删除用户" value="delete_user" />
      </el-select>
      <el-select v-model="filters.resource_type" placeholder="资源类型" clearable style="width: 160px" @change="fetchLogs">
        <el-option label="admin_user" value="admin_user" />
        <el-option label="tenant" value="tenant" />
        <el-option label="model" value="model" />
        <el-option label="provider" value="provider" />
      </el-select>
    </div>

    <el-table :data="logs" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="admin_user_id" label="用户ID" width="80" />
      <el-table-column prop="action" label="动作" width="120" />
      <el-table-column prop="resource_type" label="资源类型" width="110" />
      <el-table-column prop="resource_id" label="资源ID" width="90" />
      <el-table-column prop="detail" label="详情" min-width="200" show-overflow-tooltip />
      <el-table-column prop="ip_address" label="IP" width="130" />
      <el-table-column prop="created_at" label="时间" width="170" />
    </el-table>

    <el-pagination
      v-if="total > pageSize"
      style="margin-top: 16px; justify-content: flex-end"
      :current-page="page"
      :page-size="pageSize"
      :total="total"
      layout="prev, pager, next"
      @current-change="(p: number) => { page = p; fetchLogs() }"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listAuditLogs } from '../../api'

const logs = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filters = ref({ action: '', resource_type: '' })

const fetchLogs = async () => {
  const { data } = await listAuditLogs({
    page: page.value,
    page_size: pageSize.value,
    ...filters.value,
  })
  logs.value = data.data || []
  total.value = data.total || 0
}

onMounted(fetchLogs)
</script>
