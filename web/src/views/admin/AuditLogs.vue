<template>
  <div class="admin-page">
    <el-card header="审计日志">
      <div class="toolbar">
        <el-input v-model="userIdFilter" placeholder="用户ID" clearable style="width:120px" />
        <el-select v-model="actionFilter" placeholder="操作类型" clearable style="width:150px;margin-left:10px">
          <el-option label="登录" value="login" />
          <el-option label="提交作业" value="submit_job" />
          <el-option label="取消作业" value="cancel_job" />
          <el-option label="上传文件" value="upload_file" />
          <el-option label="下载文件" value="download_file" />
          <el-option label="删除文件" value="delete_file" />
          <el-option label="用户操作" value="update_user" />
        </el-select>
        <el-button style="margin-left:10px" @click="loadLogs">搜索</el-button>
      </div>

      <el-table :data="logs" stripe v-loading="loading" style="margin-top:10px">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" label="用户" width="100" />
        <el-table-column prop="action" label="操作" width="140">
          <template #default="{ row }">
            <el-tag size="small">{{ row.action }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="resource" label="资源" width="120" />
        <el-table-column prop="detail" label="详情" min-width="200">
          <template #default="{ row }">
            <el-tooltip :content="formatDetail(row.detail)" placement="top">
              <span class="detail-text">{{ formatDetail(row.detail)?.substring(0, 60) }}...</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="ip_address" label="IP" width="140" />
        <el-table-column prop="created_at" label="时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total"
        layout="total, prev, pager, next" @change="loadLogs" class="pagination" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { getAuditLogs } from '@/api/admin'

const logs = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const userIdFilter = ref('')
const actionFilter = ref('')

function formatDetail(d: string) {
  try { return JSON.stringify(JSON.parse(d), null, 2) } catch { return d }
}
function formatTime(t: number) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}

async function loadLogs() {
  loading.value = true
  try {
    const res = await getAuditLogs({
      page: page.value, page_size: pageSize.value,
      user_id: userIdFilter.value, action: actionFilter.value,
    })
    const data = res.data
    logs.value = data.list || []
    total.value = data.total || 0
  } catch {}
  finally { loading.value = false }
}

watch([userIdFilter, actionFilter], loadLogs)
loadLogs()
</script>

<style scoped>
.admin-page { background: #fff; padding: 16px; border-radius: 4px; }
.toolbar { display: flex; align-items: center; }
.pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
.detail-text { color: #606266; font-size: 12px; cursor: pointer; }
</style>
