<template>
  <div class="experiment-page">
    <el-tabs v-model="activeTab">
      <!-- 实验列表 -->
      <el-tab-pane label="实验列表" name="list">
        <div style="margin-bottom: 16px; display: flex; gap: 12px; align-items: center">
          <el-select v-model="filterStatus" placeholder="状态筛选" clearable style="width: 140px" @change="fetchExperiments">
            <el-option label="草稿" value="draft" />
            <el-option label="运行中" value="running" />
            <el-option label="已暂停" value="paused" />
            <el-option label="已完成" value="completed" />
          </el-select>
          <el-button type="primary" @click="showCreate">新建实验</el-button>
        </div>

        <el-table :data="experiments" border stripe>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="name" label="实验名称" min-width="160" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="statusType(row.status)">{{ statusLabel(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="变体分配" min-width="200">
            <template #default="{ row }">
              <div v-for="(weight, model) in parseVariants(row.variants)" :key="model" style="font-size: 12px">
                {{ model }}: {{ weight }}%
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="model_filter" label="模型过滤" width="120" />
          <el-table-column prop="total_requests" label="总请求" width="90" />
          <el-table-column label="操作" width="280">
            <template #default="{ row }">
              <el-button v-if="row.status === 'draft'" size="small" type="success" @click="changeStatus(row.id, 'running')">启动</el-button>
              <el-button v-if="row.status === 'running'" size="small" type="warning" @click="changeStatus(row.id, 'paused')">暂停</el-button>
              <el-button v-if="row.status === 'paused'" size="small" type="success" @click="changeStatus(row.id, 'running')">恢复</el-button>
              <el-button v-if="row.status !== 'completed'" size="small" type="info" @click="changeStatus(row.id, 'completed')">结束</el-button>
              <el-button size="small" @click="viewResults(row)">结果</el-button>
              <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 实验结果 -->
      <el-tab-pane label="实验结果" name="results">
        <div v-if="!selectedExp" style="text-align: center; padding: 40px; color: #999">
          请在实验列表中选择一个实验查看结果
        </div>
        <div v-else>
          <h3>{{ selectedExp.name }} — 结果对比</h3>
          <el-table :data="results" border stripe>
            <el-table-column prop="variant_model" label="变体模型" min-width="160" />
            <el-table-column prop="request_count" label="请求数" width="90" />
            <el-table-column prop="total_tokens" label="总Token" width="100" />
            <el-table-column label="总成本" width="100">
              <template #default="{ row }">
                ${{ Number(row.total_cost).toFixed(4) }}
              </template>
            </el-table-column>
            <el-table-column label="平均延迟(ms)" width="120">
              <template #default="{ row }">
                {{ Number(row.avg_latency_ms).toFixed(1) }}
              </template>
            </el-table-column>
            <el-table-column label="平均Token" width="100">
              <template #default="{ row }">
                {{ Number(row.avg_tokens).toFixed(1) }}
              </template>
            </el-table-column>
            <el-table-column prop="error_count" label="错误数" width="80" />
            <el-table-column label="错误率" width="80">
              <template #default="{ row }">
                {{ row.request_count > 0 ? ((row.error_count / row.request_count) * 100).toFixed(1) : 0 }}%
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 创建/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑实验' : '新建实验'" width="600px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="实验名称" required>
          <el-input v-model="form.name" placeholder="例如: GPT-4o vs Claude 对比" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" rows="2" />
        </el-form-item>
        <el-form-item label="模型过滤">
          <el-input v-model="form.model_filter" placeholder="匹配的请求模型 (空=全部)" />
        </el-form-item>
        <el-form-item label="变体配置">
          <div v-for="(v, i) in variants" :key="i" style="display: flex; gap: 8px; margin-bottom: 8px">
            <el-input v-model="v.model" placeholder="模型名称" style="flex: 2" />
            <el-input-number v-model="v.weight" :min="1" :max="100" style="flex: 1" />
            <el-button type="danger" :icon="'Delete'" circle size="small" @click="variants.splice(i, 1)" />
          </div>
          <el-button size="small" @click="variants.push({ model: '', weight: 50 })">+ 添加变体</el-button>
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
import {
  listExperiments,
  createExperiment,
  updateExperiment,
  deleteExperiment,
  updateExperimentStatus,
  getExperimentResults,
} from '../../api'

const activeTab = ref('list')
const filterStatus = ref('')
const experiments = ref<any[]>([])
const results = ref<any[]>([])
const selectedExp = ref<any>(null)

const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const form = ref({ name: '', description: '', model_filter: '' })
const variants = ref<{ model: string; weight: number }[]>([
  { model: '', weight: 50 },
  { model: '', weight: 50 },
])

const statusType = (s: string) => {
  const map: Record<string, string> = { draft: 'info', running: 'success', paused: 'warning', completed: '' }
  return map[s] || 'info'
}
const statusLabel = (s: string) => {
  const map: Record<string, string> = { draft: '草稿', running: '运行中', paused: '已暂停', completed: '已完成' }
  return map[s] || s
}

const parseVariants = (v: string) => {
  try { return JSON.parse(v) } catch { return {} }
}

const fetchExperiments = async () => {
  const { data } = await listExperiments(filterStatus.value || undefined)
  experiments.value = data.data || []
}

const showCreate = () => {
  isEdit.value = false
  form.value = { name: '', description: '', model_filter: '' }
  variants.value = [{ model: '', weight: 50 }, { model: '', weight: 50 }]
  dialogVisible.value = true
}

const submitForm = async () => {
  const variantsObj: Record<string, number> = {}
  for (const v of variants.value) {
    if (v.model.trim()) variantsObj[v.model.trim()] = v.weight
  }
  const payload = {
    ...form.value,
    variants: JSON.stringify(variantsObj),
  }

  if (isEdit.value) {
    await updateExperiment(editId.value, payload)
    ElMessage.success('更新成功')
  } else {
    await createExperiment(payload)
    ElMessage.success('创建成功')
  }
  dialogVisible.value = false
  fetchExperiments()
}

const changeStatus = async (id: number, status: string) => {
  await updateExperimentStatus(id, status)
  ElMessage.success('状态已更新')
  fetchExperiments()
}

const handleDelete = async (id: number) => {
  await ElMessageBox.confirm('确定删除此实验？', '提示', { type: 'warning' })
  await deleteExperiment(id)
  ElMessage.success('已删除')
  fetchExperiments()
}

const viewResults = async (exp: any) => {
  selectedExp.value = exp
  const { data } = await getExperimentResults(exp.id)
  results.value = data.data || []
  activeTab.value = 'results'
}

onMounted(fetchExperiments)
</script>

<style scoped>
.experiment-page {
  padding: 0;
}
</style>
