<template>
  <div class="jobs-page">
    <!-- Toolbar -->
    <div class="toolbar">
      <el-button type="primary" @click="showSubmitDialog = true">
        <el-icon><Plus /></el-icon> 提交作业
      </el-button>
      <el-select v-model="statusFilter" placeholder="按状态筛选" clearable style="width:150px;margin-left:10px">
        <el-option label="PENDING" value="PENDING" />
        <el-option label="RUNNING" value="RUNNING" />
        <el-option label="COMPLETED" value="COMPLETED" />
        <el-option label="FAILED" value="FAILED" />
        <el-option label="CANCELLED" value="CANCELLED" />
      </el-select>
      <el-button :disabled="!hasSelection" @click="handleBatchOp('cancel')" style="margin-left:10px">
        批量取消
      </el-button>
      <el-button :disabled="!hasSelection" @click="handleBatchOp('hold')">批量挂起</el-button>
      <el-button :disabled="!hasSelection" @click="handleBatchOp('release')">批量恢复</el-button>
    </div>

    <!-- Jobs table -->
    <el-table :data="jobs" stripe v-loading="loading" @selection-change="handleSelectionChange" style="margin-top:10px">
      <el-table-column type="selection" width="50" />
      <el-table-column prop="id" label="作业ID" width="100" />
      <el-table-column prop="name" label="作业名" min-width="140" />
      <el-table-column prop="partition" label="分区" width="100" />
      <el-table-column prop="state" label="状态" width="110">
        <template #default="{ row }">
          <el-tag :type="jobStateType(row.state)" size="small">{{ row.state }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="user" label="用户" width="100" />
      <el-table-column prop="submit_at" label="提交时间" width="160" />
      <el-table-column prop="run_time" label="运行时长" width="100" />
      <el-table-column prop="nodes" label="节点数" width="70" />
      <el-table-column prop="cpus" label="CPUs" width="70" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="showDetail(row.id)">详情</el-button>
          <el-button type="danger" link size="small" @click="handleCancel(row.id)">取消</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <div class="pagination">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @change="loadJobs"
      />
    </div>

    <!-- Submit Dialog -->
    <el-dialog v-model="showSubmitDialog" title="提交作业" width="700px" :close-on-click-modal="false">
      <el-tabs v-model="submitMode">
        <el-tab-pane label="表单模式" name="form">
          <el-form :model="submitForm" label-width="100px">
            <el-form-item label="作业名">
              <el-input v-model="submitForm.job_name" placeholder="可选" />
            </el-form-item>
            <el-form-item label="分区">
              <el-input v-model="submitForm.partition" placeholder="默认 hermes" />
            </el-form-item>
            <el-form-item label="节点数">
              <el-input-number v-model="submitForm.nodes" :min="1" :max="128" />
            </el-form-item>
            <el-form-item label="CPU 核数">
              <el-input-number v-model="submitForm.cpu" :min="1" :max="256" />
            </el-form-item>
            <el-form-item label="内存">
              <el-input v-model="submitForm.memory" placeholder="如: 1G, 512M" />
            </el-form-item>
            <el-form-item label="运行时长">
              <el-input v-model="submitForm.walltime" placeholder="如: 01:00:00" />
            </el-form-item>
            <el-form-item label="GPU 数">
              <el-input-number v-model="submitForm.gpu" :min="0" :max="8" />
            </el-form-item>
            <el-form-item label="输出路径">
              <el-input v-model="submitForm.output_path" placeholder="可选" />
            </el-form-item>
            <el-form-item label="脚本内容">
              <el-input v-model="submitForm.script_content" type="textarea" :rows="6" placeholder="#!/bin/bash&#10;your commands here..." />
            </el-form-item>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="高级模式" name="advanced">
          <el-form-item label="脚本内容">
            <el-input v-model="submitForm.script_content" type="textarea" :rows="12" placeholder="直接编写完整 Slurm 脚本（含 #SBATCH 指令）..." />
          </el-form-item>
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <el-button @click="showSubmitDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">提交</el-button>
      </template>
    </el-dialog>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetailDialog" title="作业详情" width="700px">
      <div v-if="jobDetail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="作业ID">{{ jobDetail.JobId || '-' }}</el-descriptions-item>
          <el-descriptions-item label="作业名">{{ jobDetail.JobName || '-' }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ jobDetail.JobState || '-' }}</el-descriptions-item>
          <el-descriptions-item label="用户">{{ jobDetail.UserId || '-' }}</el-descriptions-item>
          <el-descriptions-item label="分区">{{ jobDetail.Partition || '-' }}</el-descriptions-item>
          <el-descriptions-item label="节点数">{{ jobDetail.NumNodes || '-' }}</el-descriptions-item>
          <el-descriptions-item label="CPUs">{{ jobDetail.NumCPUs || '-' }}</el-descriptions-item>
          <el-descriptions-item label="内存">{{ jobDetail.Mem || '-' }}</el-descriptions-item>
        </el-descriptions>
        <div v-if="detailOutput" style="margin-top:10px">
          <strong>输出内容 (最后100行):</strong>
          <pre class="output-pre">{{ detailOutput }}</pre>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getJobs, submitJob, cancelJob, batchOp, getJobDetail } from '@/api/jobs'

const loading = ref(false)
const jobs = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const statusFilter = ref('')
const selectedJobs = ref<any[]>([])
const hasSelection = computed(() => selectedJobs.value.length > 0)

const showSubmitDialog = ref(false)
const showDetailDialog = ref(false)
const submitting = ref(false)
const submitMode = ref('form')
const submitForm = ref({
  job_name: '', partition: '', nodes: 1, cpu: 1,
  memory: '', walltime: '', gpu: 0, output_path: '', script_content: '',
})
const jobDetail = ref<any>(null)
const detailOutput = ref('')

function jobStateType(state: string) {
  const map: Record<string, string> = {
    RUNNING: 'success', PENDING: 'warning', COMPLETED: 'info',
    FAILED: 'danger', CANCELLED: 'info', COMPLETING: 'info',
  }
  return map[state] || 'info'
}

async function loadJobs() {
  loading.value = true
  try {
    const res = await getJobs({ page: page.value, page_size: pageSize.value })
    const data = res.data
    jobs.value = data.list || []
    total.value = data.total || 0
    // Client-side filter by status
    if (statusFilter.value) {
      jobs.value = jobs.value.filter(j => j.state === statusFilter.value)
    }
  } catch { /* handled */ }
  finally { loading.value = false }
}

function handleSelectionChange(selection: any[]) {
  selectedJobs.value = selection
}

async function handleCancel(id: string) {
  try {
    await ElMessageBox.confirm('确定要取消该作业吗？', '确认', { type: 'warning' })
    await cancelJob(id)
    ElMessage.success('作业已取消')
    loadJobs()
  } catch {}
}

async function handleBatchOp(action: string) {
  const ids = selectedJobs.value.map(j => j.id)
  try {
    await batchOp(action, ids)
    ElMessage.success('批量操作完成')
    loadJobs()
  } catch {}
}

async function handleSubmit() {
  if (!submitForm.value.script_content) {
    ElMessage.warning('请输入脚本内容')
    return
  }
  submitting.value = true
  try {
    await submitJob(submitForm.value)
    ElMessage.success('作业提交成功')
    showSubmitDialog.value = false
    submitForm.value.script_content = ''
    loadJobs()
  } catch {}
  finally { submitting.value = false }
}

async function showDetail(jobId: string) {
  try {
    const res = await getJobDetail(jobId)
    jobDetail.value = res.data.detail
    detailOutput.value = res.data.output_tail
    showDetailDialog.value = true
  } catch {}
}

onMounted(loadJobs)
</script>

<style scoped>
.jobs-page { background: #fff; padding: 16px; border-radius: 4px; }
.toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 4px; }
.pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
.output-pre { background: #1e1e1e; color: #d4d4d4; padding: 12px; border-radius: 4px; max-height: 300px; overflow: auto; font-size: 13px; white-space: pre-wrap; }
</style>
