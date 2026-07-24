import api from './index'

export function getUsers(params?: { page?: number; page_size?: number; role?: string; status?: string }) {
  return api.get('/admin/users', { params })
}

export function updateUser(id: number, data: { role?: string; quota_disk_mb?: number; quota_jobs?: number }) {
  return api.put(`/admin/users/${id}`, data)
}

export function updateUserStatus(id: number, status: string, reason?: string) {
  return api.put(`/admin/users/${id}/status`, { status, reason })
}

export function drainNode(name: string, reason: string) {
  return api.post(`/admin/nodes/${name}/drain`, { reason })
}

export function resumeNode(name: string) {
  return api.post(`/admin/nodes/${name}/resume`)
}

export function getAuditLogs(params?: {
  page?: number
  page_size?: number
  user_id?: string
  action?: string
  start_time?: string
  end_time?: string
}) {
  return api.get('/admin/audit-logs', { params })
}
