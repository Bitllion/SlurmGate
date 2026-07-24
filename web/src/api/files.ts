import api from './index'

export function listFiles(path = '') {
  return api.get('/files/list', { params: { path } })
}

export function uploadFile(file: File, path = '') {
  const form = new FormData()
  form.append('file', file)
  form.append('path', path)
  return api.post('/files/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 60000,
  })
}

export function downloadFileUrl(path: string) {
  return `/api/v1/files/download?path=${encodeURIComponent(path)}`
}

export function deleteFile(path: string) {
  return api.delete('/files/delete', { data: { path } })
}

export function renameFile(oldPath: string, newPath: string) {
  return api.put('/files/rename', { old_path: oldPath, new_path: newPath })
}

export function mkdir(path: string) {
  return api.post('/files/mkdir', { path })
}

export function readFile(path: string) {
  return api.get('/files/read', { params: { path } })
}

export function writeFile(path: string, content: string) {
  return api.put('/files/write', { path, content })
}
