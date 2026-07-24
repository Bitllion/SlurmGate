<template>
  <div class="file-panel">
    <!-- Header: path + actions -->
    <div class="fp-header">
      <div class="fp-breadcrumb">
        <el-button link size="small" @click="goUp" :disabled="!canGoUp" title="上级目录">
          <el-icon><Back /></el-icon>
        </el-button>
        <span class="fp-path-sep" v-for="(seg, i) in pathSegments" :key="i">
          <span v-if="i > 0" class="sep">/</span>
          <span class="seg" @click="goToSegment(i)">{{ seg }}</span>
        </span>
      </div>
      <div class="fp-actions">
        <el-button link size="small" title="同步到终端目录" @click="$emit('sync')">
          <el-icon><Connection /></el-icon>
        </el-button>
        <el-button link size="small" title="刷新" @click="refresh" :loading="loading">
          <el-icon><Refresh /></el-icon>
        </el-button>
        <el-upload
          :show-file-list="false"
          :http-request="handleUpload"
          :multiple="false"
          accept="*"
        >
          <el-button link size="small" title="上传文件">
            <el-icon><Upload /></el-icon>
          </el-button>
        </el-upload>
        <el-button link size="small" title="新建目录" @click="showMkdir = true">
          <el-icon><FolderAdd /></el-icon>
        </el-button>
        <el-button link size="small" title="回到根目录" @click="goHome">
          <el-icon><HomeFilled /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- File list -->
    <div class="fp-list" @dragover.prevent @drop.prevent="handleDrop">
      <div v-if="loading" class="fp-loading">加载中...</div>
      <template v-else>
        <div
          v-for="item in files"
          :key="item.name"
          class="fp-row"
          :class="{ selected: selectedPath === item.path }"
          @click="select(item)"
          @dblclick="enter(item)"
          @contextmenu.prevent="showContext($event, item)"
        >
          <el-icon :size="14" class="fp-icon">
            <Folder v-if="item.is_dir" color="#dcb67a" />
            <Document v-else color="#999" />
          </el-icon>
          <span class="fp-name" :title="item.name">{{ item.name }}</span>
          <span class="fp-size" v-if="!item.is_dir">{{ formatSize(item.size) }}</span>
          <span class="fp-size" v-else></span>
          <span class="fp-time">{{ item.mod_time }}</span>
        </div>
        <div v-if="files.length === 0" class="fp-empty">空目录</div>
      </template>
    </div>

    <!-- Status bar -->
    <div class="fp-status">
      <span>{{ files.length }} 项</span>
      <span v-if="selectedPath" class="fp-selected">{{ selectedPath }}</span>
    </div>

    <!-- Context menu -->
    <div v-if="ctxVisible" class="fp-context" :style="{ left: ctxX + 'px', top: ctxY + 'px' }">
      <div class="ctx-item" @click="ctxDownload"><el-icon><Download /></el-icon> 下载</div>
      <div class="ctx-item" @click="ctxRename"><el-icon><EditPen /></el-icon> 重命名</div>
      <div class="ctx-item danger" @click="ctxDelete"><el-icon><Delete /></el-icon> 删除</div>
    </div>

    <!-- Rename dialog -->
    <el-dialog v-model="showRename" title="重命名" width="340px" :close-on-click-modal="false">
      <el-input v-model="renameName" placeholder="新名称" @keyup.enter="doRename" />
      <template #footer>
        <el-button @click="showRename = false" size="small">取消</el-button>
        <el-button type="primary" @click="doRename" size="small" :loading="renaming">确认</el-button>
      </template>
    </el-dialog>

    <!-- Mkdir dialog -->
    <el-dialog v-model="showMkdir" title="新建目录" width="340px" :close-on-click-modal="false">
      <el-input v-model="mkdirName" placeholder="目录名" @keyup.enter="doMkdir" />
      <template #footer>
        <el-button @click="showMkdir = false" size="small">取消</el-button>
        <el-button type="primary" @click="doMkdir" size="small" :loading="mkdirIng">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Folder, Document, Upload, Refresh, Back, HomeFilled,
  FolderAdd, Download, EditPen, Delete, Connection,
} from '@element-plus/icons-vue'
import * as TermFiles from '@/api/terminal-files'

interface FileItem {
  name: string
  path: string
  size: number
  is_dir: boolean
  mod_time: string
  mode: string
}

const props = defineProps<{ enabled: boolean }>()
const emit = defineEmits<{ sync: [] }>()

const currentPath = ref('.')
const files = ref<FileItem[]>([])
const loading = ref(false)
const selectedPath = ref('')

// Context menu
const ctxVisible = ref(false)
const ctxX = ref(0)
const ctxY = ref(0)
const ctxItem = ref<FileItem | null>(null)

// Dialogs
const showRename = ref(false)
const renameName = ref('')
const renaming = ref(false)
const showMkdir = ref(false)
const mkdirName = ref('')
const mkdirIng = ref(false)

// Path segments for breadcrumb
const pathSegments = computed(() => {
  if (currentPath.value === '.' || currentPath.value === '/') return ['/']
  const p = currentPath.value.startsWith('/') ? currentPath.value : '/' + currentPath.value
  return ['/'].concat(p.replace(/^\/+/, '').split('/').filter(Boolean))
})

const canGoUp = computed(() => currentPath.value !== '.' && currentPath.value !== '/')

function formatPath(segments: string[], toIndex: number): string {
  if (toIndex === 0) return '.'
  return '/' + segments.slice(1, toIndex + 1).join('/')
}

function goToSegment(index: number) {
  currentPath.value = formatPath(pathSegments.value, index)
  refresh()
}

function goUp() {
  const p = currentPath.value
  if (p === '.' || p === '/') return
  const parent = p.substring(0, p.lastIndexOf('/'))
  currentPath.value = parent || '.'
  refresh()
}

function goHome() {
  currentPath.value = '.'
  refresh()
}

async function refresh() {
  if (!props.enabled) return
  loading.value = true
  try {
    const res: any = await TermFiles.listFiles(currentPath.value)
    files.value = res.data?.files || []
    // Sort: dirs first, then by name
    files.value.sort((a, b) => {
      if (a.is_dir !== b.is_dir) return a.is_dir ? -1 : 1
      return a.name.localeCompare(b.name)
    })
  } catch (e: any) {
    ElMessage.error('加载文件列表失败: ' + (e?.message || 'unknown'))
  } finally {
    loading.value = false
  }
}

function select(item: FileItem) {
  selectedPath.value = item.path
}

function enter(item: FileItem) {
  if (item.is_dir) {
    currentPath.value = item.path
    refresh()
  }
}

function formatSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'K', 'M', 'G', 'T']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

// Context menu
function showContext(e: MouseEvent, item: FileItem) {
  ctxItem.value = item
  selectedPath.value = item.path
  ctxX.value = e.clientX
  ctxY.value = e.clientY
  ctxVisible.value = true
  setTimeout(() => { document.addEventListener('click', hideContext) }, 0)
}

function hideContext() {
  ctxVisible.value = false
  ctxItem.value = null
  document.removeEventListener('click', hideContext)
}

function ctxDownload() {
  if (ctxItem.value && !ctxItem.value.is_dir) {
    window.open(TermFiles.downloadFileUrl(ctxItem.value.path), '_blank')
  }
  hideContext()
}

function ctxRename() {
  if (ctxItem.value) {
    renameName.value = ctxItem.value.name
    showRename.value = true
  }
  hideContext()
}

async function ctxDelete() {
  if (!ctxItem.value) { hideContext(); return }
  try {
    await ElMessageBox.confirm(`确认删除 ${ctxItem.value.name}？`, '删除', {
      type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消',
    })
  } catch { hideContext(); return }
  hideContext()
  try {
    await TermFiles.deleteFile(ctxItem.value!.path)
    ElMessage.success('已删除')
    refresh()
  } catch (e: any) {
    ElMessage.error('删除失败: ' + (e?.message || ''))
  }
}

async function doRename() {
  if (!renameName.value || !ctxItem.value) return
  renaming.value = true
  try {
    const dir = currentPath.value === '.' ? '' : currentPath.value + '/'
    await TermFiles.renameFile(ctxItem.value.path, dir + renameName.value)
    ElMessage.success('已重命名')
    showRename.value = false
    refresh()
  } catch (e: any) {
    ElMessage.error('重命名失败: ' + (e?.message || ''))
  } finally {
    renaming.value = false
  }
}

async function doMkdir() {
  if (!mkdirName.value) return
  mkdirIng.value = true
  try {
    const dir = currentPath.value === '.' ? '' : currentPath.value + '/'
    await TermFiles.mkdir(dir + mkdirName.value)
    ElMessage.success('目录已创建')
    showMkdir.value = false
    mkdirName.value = ''
    refresh()
  } catch (e: any) {
    ElMessage.error('创建目录失败: ' + (e?.message || ''))
  } finally {
    mkdirIng.value = false
  }
}

// Upload handler for el-upload
async function handleUpload(options: any) {
  const file = options.file as File
  try {
    await TermFiles.uploadFile(file, currentPath.value)
    ElMessage.success('上传成功')
    refresh()
  } catch (e: any) {
    ElMessage.error('上传失败: ' + (e?.message || ''))
  }
}

// Drag-drop upload
async function handleDrop(e: DragEvent) {
  const files = e.dataTransfer?.files
  if (!files || files.length === 0) return
  for (let i = 0; i < files.length; i++) {
    try {
      await TermFiles.uploadFile(files[i], currentPath.value)
    } catch (e: any) {
      ElMessage.error('上传失败: ' + files[i].name)
    }
  }
  ElMessage.success('上传完成')
  refresh()
}

watch(() => props.enabled, (val) => {
  if (val) refresh()
})

// Navigate to a specific path (called by parent terminal for sync)
function navigateTo(targetPath: string) {
  if (!targetPath) return
  currentPath.value = targetPath.startsWith('/') ? targetPath : '/' + targetPath
  refresh()
}

onMounted(() => {
  if (props.enabled) refresh()
})

defineExpose({ refresh, navigateTo, goHome })
</script>

<style scoped>
.file-panel {
  background: #252526;
  border-right: 1px solid #333;
  display: flex;
  flex-direction: column;
  height: 100%;
  font-size: 12px;
  color: #ccc;
  user-select: none;
}

.fp-header {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 8px;
  border-bottom: 1px solid #333;
  flex-shrink: 0;
}

.fp-breadcrumb {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 2px;
  min-width: 0;
  overflow: hidden;
}

.fp-breadcrumb .sep {
  color: #555;
  margin: 0 2px;
}

.fp-breadcrumb .seg {
  cursor: pointer;
  color: #aaa;
  white-space: nowrap;
}

.fp-breadcrumb .seg:hover {
  color: #fff;
  text-decoration: underline;
}

.fp-actions {
  display: flex;
  gap: 2px;
  flex-shrink: 0;
}

.fp-actions :deep(.el-button) {
  color: #999;
  padding: 2px 4px;
}

.fp-actions :deep(.el-button:hover) {
  color: #fff;
  background: #444;
}

.fp-list {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
}

.fp-loading, .fp-empty {
  padding: 20px;
  text-align: center;
  color: #666;
}

.fp-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  cursor: pointer;
  border-bottom: 1px solid #2a2a2a;
}

.fp-row:hover {
  background: #2a2d2e;
}

.fp-row.selected {
  background: #094771;
}

.fp-icon {
  flex-shrink: 0;
}

.fp-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.fp-size {
  width: 60px;
  text-align: right;
  color: #888;
  flex-shrink: 0;
}

.fp-time {
  width: 130px;
  color: #666;
  flex-shrink: 0;
}

.fp-status {
  display: flex;
  justify-content: space-between;
  padding: 3px 8px;
  border-top: 1px solid #333;
  color: #666;
  font-size: 11px;
  flex-shrink: 0;
}

.fp-selected {
  color: #888;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Context menu */
.fp-context {
  position: fixed;
  background: #333;
  border: 1px solid #555;
  border-radius: 4px;
  padding: 4px 0;
  z-index: 9999;
  min-width: 120px;
  box-shadow: 0 4px 12px rgba(0,0,0,.5);
}

.ctx-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 16px;
  cursor: pointer;
  color: #ccc;
  font-size: 12px;
}

.ctx-item:hover {
  background: #094771;
}

.ctx-item.danger {
  color: #f56c6c;
}

.ctx-item.danger:hover {
  background: #5c1a1a;
}
</style>
