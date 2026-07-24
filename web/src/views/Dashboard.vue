<template>
  <div class="dashboard">
    <!-- Stats cards -->
    <el-row :gutter="16">
      <el-col :span="6" v-for="stat in stats" :key="stat.label">
        <el-card shadow="hover">
          <div class="stat-card">
            <div class="stat-value" :style="{ color: stat.color }">{{ stat.value }}</div>
            <div class="stat-label">{{ stat.label }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Charts row -->
    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="12">
        <el-card header="CPU 利用率" shadow="hover">
          <div class="chart-container">
            <div ref="cpuChart" style="height:300px"></div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card header="内存利用率" shadow="hover">
          <div class="chart-container">
            <div ref="memChart" style="height:300px"></div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Partitions & Nodes -->
    <el-row :gutter="16" style="margin-top:16px">
      <el-col :span="12">
        <el-card header="分区列表" shadow="hover">
          <el-table :data="partitions" size="small" stripe>
            <el-table-column prop="name" label="分区名" />
            <el-table-column prop="avail" label="状态">
              <template #default="{ row }">
                <el-tag :type="row.avail === 'up' ? 'success' : 'danger'" size="small">{{ row.avail }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="nodes" label="节点数" width="80" />
            <el-table-column prop="timelimit" label="最大时长" />
          </el-table>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card header="节点状态" shadow="hover">
          <el-table :data="nodes" size="small" stripe>
            <el-table-column prop="name" label="节点名" />
            <el-table-column prop="state" label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="nodeStateType(row.state)" size="small">{{ row.state }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="cpu_usage" label="CPU" width="80">
              <template #default="{ row }">{{ row.cpu_usage?.toFixed(1) }}%</template>
            </el-table-column>
            <el-table-column prop="mem_usage" label="内存" width="80">
              <template #default="{ row }">{{ row.mem_usage?.toFixed(1) }}%</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import { getOverview, getNodes, getPartitions } from '@/api/dashboard'

const cpuChart = ref<HTMLElement>()
const memChart = ref<HTMLElement>()
let cpuInstance: echarts.ECharts | null = null
let memInstance: echarts.ECharts | null = null

const stats = ref([
  { label: '总节点', value: '-', color: '#409EFF' },
  { label: '运行作业', value: '-', color: '#67C23A' },
  { label: '排队作业', value: '-', color: '#E6A23C' },
  { label: 'CPU 利用率', value: '-', color: '#F56C6C' },
])

const nodes = ref<any[]>([])
const partitions = ref<any[]>([])
let refreshTimer: any = null

function nodeStateType(state: string) {
  const map: Record<string, string> = {
    idle: 'success', alloc: 'warning', mix: 'warning',
    down: 'danger', drain: 'danger', drained: 'danger',
  }
  return map[state?.toLowerCase()] || 'info'
}

async function loadData() {
  try {
    const [ovRes, nodesRes, partsRes] = await Promise.all([
      getOverview(),
      getNodes(),
      getPartitions(),
    ])
    const ov = ovRes.data
    stats.value = [
      { label: '总节点 (在线/' + ov.total_nodes + ')', value: ov.idle_nodes + '/' + ov.total_nodes, color: '#409EFF' },
      { label: '运行作业', value: ov.job_running, color: '#67C23A' },
      { label: '排队作业', value: ov.job_pending, color: '#E6A23C' },
      { label: 'CPU 利用率', value: ov.cpu_percent?.toFixed(1) + '%', color: '#F56C6C' },
    ]
    nodes.value = nodesRes.data || []
    partitions.value = partsRes.data || []
  } catch {}
}

function initCharts() {
  if (cpuChart.value) {
    cpuInstance = echarts.init(cpuChart.value)
    cpuInstance.setOption({
      tooltip: { trigger: 'axis' },
      xAxis: { type: 'category', data: ['0h', '4h', '8h', '12h', '16h', '20h', '24h'] },
      yAxis: { type: 'value', max: 100, axisLabel: { formatter: '{value}%' } },
      series: [{ data: [5, 8, 12, 15, 20, 18, 10], type: 'line', smooth: true, areaStyle: {} }],
    })
  }
  if (memChart.value) {
    memInstance = echarts.init(memChart.value)
    memInstance.setOption({
      tooltip: { trigger: 'axis' },
      xAxis: { type: 'category', data: ['0h', '4h', '8h', '12h', '16h', '20h', '24h'] },
      yAxis: { type: 'value', max: 100, axisLabel: { formatter: '{value}%' } },
      series: [{ data: [20, 25, 30, 28, 22, 24, 18], type: 'line', smooth: true, areaStyle: {}, color: '#67C23A' }],
    })
  }
}

onMounted(() => {
  loadData()
  refreshTimer = setInterval(loadData, 10000)
  setTimeout(initCharts, 200)
})

onUnmounted(() => {
  clearInterval(refreshTimer)
  cpuInstance?.dispose()
  memInstance?.dispose()
})
</script>

<style scoped>
.stat-card { text-align: center; padding: 10px 0; }
.stat-value { font-size: 28px; font-weight: bold; margin-bottom: 8px; }
.stat-label { font-size: 13px; color: #909399; }
.chart-container { padding: 10px; }
</style>
