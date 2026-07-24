import api from './index'

export function listFiles(path = '.') {
  return api.get('/terminal-files/list', { params: { path } })
}

export function uploadFile(file: File, path = '.') {
  const form = new FormData()
  form.append('file', file)
  form.append('path', path)
  return api.post('/terminal-files/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 120000,
  })
}

export function downloadFileUrl(path: string) {
  return `/api/v1/terminal-files/download?path=${encodeURIComponent(path)}`
}

export function deleteFile(path: string) {
  return api.delete('/terminal-files/delete', { data: { path } })
}

export function renameFile(oldPath: string, newPath: string) {
  return api.put('/terminal-files/rename', { old_path: oldPath, new_path: newPath })
}

export function mkdir(path: string) {
  return api.post('/terminal-files/mkdir', { path })
}

export function readFile(path: string) {
  return api.get('/terminal-files/read', { params: { path } })
}

export function writeFile(path: string, content: string) {
  return api.put('/terminal-files/write', { path, content })
}
