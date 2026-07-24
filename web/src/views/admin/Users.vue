<template>
  <div class="admin-page">
    <el-card header="用户管理">
      <div class="toolbar">
        <el-select v-model="roleFilter" placeholder="按角色" clearable style="width:120px">
          <el-option label="admin" value="admin" />
          <el-option label="user" value="user" />
        </el-select>
        <el-select v-model="statusFilter" placeholder="按状态" clearable style="width:120px;margin-left:10px">
          <el-option label="active" value="active" />
          <el-option label="pending" value="pending" />
          <el-option label="inactive" value="inactive" />
        </el-select>
        <el-button style="margin-left:10px" @click="loadUsers">刷新</el-button>
      </div>

      <el-table :data="users" stripe v-loading="loading" style="margin-top:10px">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="email" label="邮箱" width="180" />
        <el-table-column prop="role" label="角色" width="80">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : ''" size="small">{{ row.role }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="quota_disk_mb" label="磁盘配额(MB)" width="120" />
        <el-table-column prop="quota_jobs" label="最大作业数" width="100" />
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === 'pending'" type="success" size="small" @click="approveUser(row)">通过</el-button>
            <el-button v-if="row.status === 'active'" type="warning" size="small" @click="disableUser(row)">禁用</el-button>
            <el-button v-if="row.status === 'inactive'" type="primary" size="small" @click="enableUser(row)">启用</el-button>
            <el-button size="small" @click="editUser(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total"
        layout="total, prev, pager, next" @change="loadUsers" class="pagination" />
    </el-card>

    <!-- Edit Dialog -->
    <el-dialog v-model="showEdit" title="编辑用户" width="500px">
      <el-form v-if="editingUser" :model="editForm" label-width="120px">
        <el-form-item label="角色">
          <el-select v-model="editForm.role">
            <el-option label="admin" value="admin" />
            <el-option label="user" value="user" />
          </el-select>
        </el-form-item>
        <el-form-item label="磁盘配额 (MB)">
          <el-input-number v-model="editForm.quota_disk_mb" :min="0" />
        </el-form-item>
        <el-form-item label="最大作业数">
          <el-input-number v-model="editForm.quota_jobs" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="saveEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { getUsers, updateUser, updateUserStatus } from '@/api/admin'

const users = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const roleFilter = ref('')
const statusFilter = ref('')
const showEdit = ref(false)
const editingUser = ref<any>(null)
const editForm = ref({ role: '', quota_disk_mb: 0, quota_jobs: 0 })

function statusType(s: string) {
  return { active: 'success', pending: 'warning', inactive: 'danger' }[s] || ''
}
function formatTime(t: string) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}

async function loadUsers() {
  loading.value = true
  try {
    const res = await getUsers({ page: page.value, page_size: pageSize.value, role: roleFilter.value, status: statusFilter.value })
    const data = res.data
    users.value = data.list || []
    total.value = data.total || 0
  } catch {}
  finally { loading.value = false }
}

async function approveUser(user: any) {
  await updateUserStatus(user.id, 'active')
  ElMessage.success('用户已通过审核')
  loadUsers()
}
async function disableUser(user: any) {
  await updateUserStatus(user.id, 'inactive')
  ElMessage.success('用户已禁用')
  loadUsers()
}
async function enableUser(user: any) {
  await updateUserStatus(user.id, 'active')
  ElMessage.success('用户已启用')
  loadUsers()
}
function editUser(user: any) {
  editingUser.value = user
  editForm.value = { role: user.role, quota_disk_mb: user.quota_disk_mb, quota_jobs: user.quota_jobs }
  showEdit.value = true
}
async function saveEdit() {
  if (!editingUser.value) return
  await updateUser(editingUser.value.id, editForm.value)
  ElMessage.success('保存成功')
  showEdit.value = false
  loadUsers()
}

watch([roleFilter, statusFilter], loadUsers)
loadUsers()
</script>

<style scoped>
.admin-page { background: #fff; padding: 16px; border-radius: 4px; }
.toolbar { display: flex; align-items: center; }
.pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
