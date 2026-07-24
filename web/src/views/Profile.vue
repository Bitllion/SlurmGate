<template>
  <div class="profile-page">
    <el-card header="个人信息">
      <el-form :model="profile" label-width="120px">
        <el-form-item label="用户名">
          <el-input :model-value="profile.username" disabled />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="profile.email" />
        </el-form-item>
        <el-form-item label="角色">
          <el-tag :type="profile.role === 'admin' ? 'danger' : ''">{{ profile.role }}</el-tag>
        </el-form-item>
        <el-form-item label="状态">
          <el-tag :type="profile.status === 'active' ? 'success' : 'warning'">{{ profile.status }}</el-tag>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleUpdateProfile">保存修改</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card header="修改密码" style="margin-top:16px">
      <el-form :model="passwordForm" label-width="120px">
        <el-form-item label="旧密码">
          <el-input v-model="passwordForm.old_password" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="passwordForm.new_password" type="password" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleChangePassword">修改密码</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card header="SSH 公钥" style="margin-top:16px">
      <el-form label-width="120px">
        <el-form-item label="SSH 公钥">
          <el-input v-model="sshKey" type="textarea" :rows="4" placeholder="粘贴你的 SSH 公钥..." />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleUpdateSSH">更新 SSH 公钥</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getProfile, updateProfile, changePassword, updateSSHKey } from '@/api/auth'

const profile = reactive({ username: '', email: '', role: '', status: '' })
const sshKey = ref('')
const passwordForm = reactive({ old_password: '', new_password: '' })

onMounted(async () => {
  try {
    const res = await getProfile()
    Object.assign(profile, res.data)
    sshKey.value = res.data.ssh_public_key || ''
  } catch {}
})

async function handleUpdateProfile() {
  try {
    await updateProfile({ email: profile.email })
    ElMessage.success('保存成功')
  } catch {}
}

async function handleChangePassword() {
  if (!passwordForm.old_password || !passwordForm.new_password) {
    ElMessage.warning('请输入旧密码和新密码')
    return
  }
  try {
    await changePassword(passwordForm.old_password, passwordForm.new_password)
    ElMessage.success('密码修改成功')
    passwordForm.old_password = ''
    passwordForm.new_password = ''
  } catch {}
}

async function handleUpdateSSH() {
  try {
    await updateSSHKey(sshKey.value)
    ElMessage.success('SSH 公钥已更新')
  } catch {}
}
</script>

<style scoped>
.profile-page { max-width: 700px; }
</style>
