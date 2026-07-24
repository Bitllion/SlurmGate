<template>
  <div class="admin-page">
    <el-card header="节点管理">
      <el-table :data="nodes" stripe v-loading="loading">
        <el-table-column prop="name" label="节点名" width="120" />
        <el-table-column prop="state" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="stateType(row.state)" size="small">{{ row.state }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="cpu_usage" label="CPU 使用率" width="110">
          <template #default="{ row }">{{ row.cpu_usage?.toFixed(1) }}%</template>
        </el-table-column>
        <el-table-column prop="mem_usage" label="内存使用率" width="110">
          <template #default="{ row }">{{ row.mem_usage?.toFixed(1) }}%</template>
        </el-table-column>
        <el-table-column prop="load" label="负载" width="80" />
        <el-table-column prop="partitions" label="所属分区" width="120" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="showNodeDetail(row)">详情</el-button>
            <el-button v-if="row.state !== 'drain'" type="warning" size="small" @click="drainNodeClick(row)">Drain</el-button>
            <el-button v-if="row.state === 'drain'" type="success" size="small" @click="resumeNodeClick(row)">Resume</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetail" title="节点详情" width="600px">
      <el-descriptions v-if="nodeDetail" :column="2" border>
        <el-descriptions-item label="节点名">{{ nodeDetail.name }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ nodeDetail.state }}</el-descriptions-item>
        <el-descriptions-item label="架构">{{ nodeDetail.arch }}</el-descriptions-item>
        <el-descriptions-item label="操作系统">{{ nodeDetail.os }}</el-descriptions-item>
        <el-descriptions-item label="总 CPU">{{ nodeDetail.cpu_total }}</el-descriptions-item>
        <el-descriptions-item label="已分配 CPU">{{ nodeDetail.cpu_alloc }}</el-descriptions-item>
        <el-descriptions-item label="总内存">{{ nodeDetail.mem_total_mb }} MB</el-descriptions-item>
        <el-descriptions-item label="空闲内存">{{ nodeDetail.free_mem_mb }} MB</el-descriptions-item>
        <el-descriptions-item label="节点地址">{{ nodeDetail.addr }}</el-descriptions-item>
        <el-descriptions-item label="主机名">{{ nodeDetail.hostname }}</el-descriptions-item>
        <el-descriptions-item label="原因" v-if="nodeDetail.reason">{{ nodeDetail.reason }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getNodes, getNodeDetail } from '@/api/dashboard'
import { drainNode, resumeNode } from '@/api/admin'

const nodes = ref<any[]>([])
const loading = ref(false)
const showDetail = ref(false)
const nodeDetail = ref<any>(null)

function stateType(s: string) {
  const map: Record<string, string> = { idle: 'success', alloc: 'warning', drain: 'danger', down: 'danger' }
  return map[s?.toLowerCase()] || 'info'
}

async function loadNodes() {
  loading.value = true
  try {
    const res = await getNodes()
    nodes.value = res.data || []
  } catch {}
  finally { loading.value = false }
}

async function showNodeDetail(row: any) {
  try {
    const res = await getNodeDetail(row.name)
    nodeDetail.value = res.data
    showDetail.value = true
  } catch {}
}

async function drainNodeClick(row: any) {
  try {
    const { value: reason } = await ElMessageBox.prompt('请输入 Drain 原因', 'Drain 节点', { inputType: 'textarea' })
    await drainNode(row.name, reason || 'administrative drain')
    ElMessage.success('节点已设为 Drain')
    loadNodes()
  } catch {}
}

async function resumeNodeClick(row: any) {
  await resumeNode(row.name)
  ElMessage.success('节点已恢复')
  loadNodes()
}

onMounted(loadNodes)
</script>

<style scoped>
.admin-page { background: #fff; padding: 16px; border-radius: 4px; }
</style>
