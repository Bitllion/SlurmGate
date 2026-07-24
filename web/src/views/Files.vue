<template>
  <div class="files-page">
    <!-- Toolbar -->
    <div class="toolbar">
      <el-button @click="loadFiles('/')" :type="currentPath === '/' ? 'primary' : ''">
        <el-icon><HomeFilled /></el-icon> 根目录
      </el-button>
      <el-button @click="loadFiles(parentPath)">
        <el-icon><ArrowLeft /></el-icon> 上级
      </el-button>
      <el-input v-model="pathInput" placeholder="输入路径跳转" style="width:300px;margin-left:10px" @keyup.enter="loadFiles(pathInput)">
        <template #prepend>/</template>
      </el-input>
      <el-button style="margin-left:10px" @click="showMkdir = true">
        <el-icon><FolderAdd /></el-icon> 新建文件夹
      </el-button>
      <el-upload :show-file-list="false" :before-upload="handleUpload" style="display:inline-block;margin-left:10px">
        <el-button><el-icon><Upload /></el-icon> 上传</el-button>
      </el-upload>
    </div>

    <!-- Breadcrumb -->
    <el-breadcrumb separator="/" style="margin: 10px 0">
      <el-breadcrumb-item v-for="(p, i) in breadcrumbs" :key="i">
        <a href="javascript:void(0)" @click="loadFiles(p.path)">{{ i === 0 ? '根目录' : p.name }}</a>
      </el-breadcrumb-item>
    </el-breadcrumb>

    <!-- File table -->
    <el-table :data="files" stripe v-loading="loading" @row-dblclick="handleDblClick" highlight-current-row>
      <el-table-column label="文件名" min-width="300">
        <template #default="{ row }">
          <span class="file-name">
            <el-icon v-if="row.is_dir" color="#409EFF"><Folder /></el-icon>
            <el-icon v-else color="#909399"><Document /></el-icon>
            <span style="margin-left:6px;cursor:pointer" @click="row.is_dir ? loadFiles(row.path) : previewFile(row)">
              {{ row.name }}
            </span>
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="size" label="大小" width="120">
        <template #default="{ row }">{{ row.is_dir ? '-' : formatSize(row.size) }}</template>
      </el-table-column>
      <el-table-column prop="mod_time" label="修改时间" width="180" />
      <el-table-column prop="mode" label="权限" width="120" />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="downloadFile(row)">下载</el-button>
          <el-button link type="warning" size="small" @click="startRename(row)">重命名</el-button>
          <el-button link type="danger" size="small" @click="deleteItem(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Preview Dialog -->
    <el-dialog v-model="showPreview" :title="previewFileInfo?.name || '预览'" width="900px" class="preview-dialog">
      <CodeEditor v-model="editContent" :filename="previewFileInfo?.name" v-if="isTextFile" />
      <div v-else class="binary-preview">无法预览此类型的文件（大文件或二进制文件）</div>
      <template #footer v-if="isTextFile">
        <el-button type="primary" @click="saveFile">保存</el-button>
        <el-button @click="showPreview = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- Mkdir Dialog -->
    <el-dialog v-model="showMkdir" title="新建文件夹" width="400px">
      <el-input v-model="newDirName" placeholder="文件夹名称" @keyup.enter="handleMkdir" />
      <template #footer>
        <el-button type="primary" @click="handleMkdir">创建</el-button>
      </template>
    </el-dialog>

    <!-- Rename Dialog -->
    <el-dialog v-model="showRename" title="重命名" width="400px">
      <el-input v-model="renameTo" placeholder="新名称" @keyup.enter="handleRename" />
      <template #footer>
        <el-button type="primary" @click="handleRename">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import * as filesApi from '@/api/files'
import CodeEditor from '@/components/CodeEditor.vue'

const files = ref<any[]>([])
const currentPath = ref('/')
const pathInput = ref('/')
const loading = ref(false)
const showMkdir = ref(false)
const newDirName = ref('')
const showRename = ref(false)
const renameTo = ref('')
const renamingItem = ref<any>(null)
const showPreview = ref(false)
const previewFileInfo = ref<any>(null)
const editContent = ref('')
const isTextFile = ref(true)

const breadcrumbs = computed(() => {
  const parts = currentPath.value.split('/').filter(Boolean)
  const crumbs = [{ name: '', path: '/' }]
  for (let i = 0; i < parts.length; i++) {
    crumbs.push({ name: parts[i], path: '/' + parts.slice(0, i + 1).join('/') })
  }
  return crumbs
})
const parentPath = computed(() => {
  const p = currentPath.value.replace(/\/$/, '').replace(/\/[^/]+$/, '')
  return p || '/'
})

function formatSize(bytes: number) {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / 1024 / 1024).toFixed(1) + ' MB'
}

async function loadFiles(path: string) {
  loading.value = true
  try {
    const res = await filesApi.listFiles(path)
    const data = res.data
    files.value = data.files || []
    currentPath.value = data.path || path
    pathInput.value = currentPath.value
  } catch {}
  finally { loading.value = false }
}

function handleDblClick(row: any) {
  if (row.is_dir) {
    loadFiles(row.path)
  }
}

async function handleUpload(file: File) {
  try {
    await filesApi.uploadFile(file, currentPath.value)
    ElMessage.success('文件上传成功')
    loadFiles(currentPath.value)
  } catch {}
  return false
}

function downloadFile(row: any) {
  window.open(filesApi.downloadFileUrl(row.path))
}

function deleteItem(row: any) {
  ElMessageBox.confirm('确定要删除 ' + row.name + ' 吗？', '确认删除', { type: 'warning' }).then(async () => {
    await filesApi.deleteFile(row.path)
    ElMessage.success('删除成功')
    loadFiles(currentPath.value)
  }).catch(() => {})
}

function startRename(row: any) {
  renamingItem.value = row
  renameTo.value = row.name
  showRename.value = true
}

async function handleRename() {
  if (!renamingItem.value || !renameTo.value) return
  const oldPath = renamingItem.value.path
  const parts = oldPath.split('/')
  parts[parts.length - 1] = renameTo.value
  const newPath = parts.join('/')
  await filesApi.renameFile(oldPath, newPath)
  ElMessage.success('重命名成功')
  showRename.value = false
  loadFiles(currentPath.value)
}

async function handleMkdir() {
  if (!newDirName.value) return
  const p = currentPath.value === '/' ? '/' + newDirName.value : currentPath.value + '/' + newDirName.value
  await filesApi.mkdir(p)
  ElMessage.success('文件夹已创建')
  showMkdir.value = false
  newDirName.value = ''
  loadFiles(currentPath.value)
}

async function previewFile(row: any) {
  previewFileInfo.value = row
  const ext = row.name.split('.').pop()?.toLowerCase()
  const textExts = ['sh', 'txt', 'py', 'go', 'js', 'ts', 'vue', 'html', 'css', 'json', 'yaml', 'yml', 'md', 'log', 'out', 'cfg', 'conf', 'env', 'c', 'cpp', 'h', 'java', 'rb', 'pl', 'r', 'toml']
  isTextFile.value = textExts.includes(ext || '') || row.size < 10 * 1024
  if (isTextFile.value) {
    try {
      const res = await filesApi.readFile(row.path)
      editContent.value = res.data.content
    } catch {
      editContent.value = ''
    }
  }
  showPreview.value = true
}

async function saveFile() {
  if (!previewFileInfo.value) return
  try {
    await filesApi.writeFile(previewFileInfo.value.path, editContent.value)
    ElMessage.success('保存成功')
  } catch {}
}

// Init
loadFiles('/')
</script>

<style scoped>
.files-page { background: #fff; padding: 16px; border-radius: 4px; }
.toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 4px; }
.file-name { display: flex; align-items: center; }
.binary-preview { color: #909399; text-align: center; padding: 40px; }
.preview-dialog :deep(.el-dialog__body) { padding-top: 8px; }
</style>
