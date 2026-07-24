<template>
  <el-container class="layout">
    <el-aside width="220px" class="sidebar">
      <div class="logo">
        <h2>Slurm-Web</h2>
        <span class="subtitle">集群管理门户</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
      >
        <el-menu-item index="/">
          <el-icon><DataAnalysis /></el-icon>
          <span>集群看板</span>
        </el-menu-item>
        <el-menu-item index="/jobs">
          <el-icon><List /></el-icon>
          <span>作业管理</span>
        </el-menu-item>
        <el-menu-item index="/files">
          <el-icon><FolderOpened /></el-icon>
          <span>文件管理</span>
        </el-menu-item>
        <el-menu-item index="/terminal">
          <el-icon><Monitor /></el-icon>
          <span>网页终端</span>
        </el-menu-item>

        <template v-if="userInfo?.role === 'admin'">
          <el-sub-menu index="admin">
            <template #title>
              <el-icon><Setting /></el-icon>
              <span>后台管理</span>
            </template>
            <el-menu-item index="/admin/users">
              <el-icon><UserFilled /></el-icon>
              <span>用户管理</span>
            </el-menu-item>
            <el-menu-item index="/admin/nodes">
              <el-icon><Connection /></el-icon>
              <span>节点管理</span>
            </el-menu-item>
            <el-menu-item index="/admin/audit-logs">
              <el-icon><Document /></el-icon>
              <span>审计日志</span>
            </el-menu-item>
          </el-sub-menu>
        </template>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <div v-if="alerts.length > 0" class="alert-badge">
            <el-badge :value="alerts.length" type="danger">
              <el-button type="danger" size="small" @click="showAlerts = true">
                <el-icon><Warning /></el-icon> 异常
              </el-button>
            </el-badge>
          </div>
        </div>
        <div class="header-right">
          <el-dropdown trigger="click">
            <span class="user-info">
              <el-icon><User /></el-icon>
              {{ userInfo?.username || 'Loading...' }}
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="$router.push('/profile')">
                  <el-icon><User /></el-icon> 个人信息
                </el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">
                  <el-icon><SwitchButton /></el-icon> 退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>

    <!-- Alerts dialog -->
    <el-dialog v-model="showAlerts" title="集群异常告警" width="500px">
      <div v-for="(alert, idx) in alerts" :key="idx" class="alert-item">
        <el-tag :type="alert.level === 'danger' ? 'danger' : 'warning'">
          {{ alert.level === 'danger' ? '严重' : '警告' }}
        </el-tag>
        <span style="margin-left: 10px">{{ alert.message }}</span>
      </div>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/auth'
import { getOverview } from '@/api/dashboard'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const userInfo = computed(() => authStore.userInfo)
const activeMenu = computed(() => route.path)
const showAlerts = ref(false)
const alerts = ref<any[]>([])

onMounted(async () => {
  if (!authStore.userInfo) {
    await authStore.fetchProfile()
  }
  try {
    const res = await getOverview()
    alerts.value = res.data.alerts || []
  } catch {}
})

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.layout {
  height: 100vh;
}
.sidebar {
  background-color: #304156;
  overflow-y: auto;
}
.logo {
  padding: 20px 16px;
  text-align: center;
  border-bottom: 1px solid rgba(255,255,255,0.1);
}
.logo h2 {
  color: #fff;
  font-size: 18px;
  margin: 0;
}
.logo .subtitle {
  color: #8b949e;
  font-size: 12px;
}
.header {
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #e4e7ed;
  padding: 0 20px;
  height: 50px;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 15px;
}
.user-info {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 14px;
}
.main-content {
  background: #f0f2f5;
  padding: 20px;
  overflow-y: auto;
}
.alert-item {
  padding: 8px 0;
  display: flex;
  align-items: center;
}
</style>
