import api from './index'

export function getOverview() {
  return api.get('/dashboard/overview')
}

export function getNodes(params?: { partition?: string; state?: string; search?: string }) {
  return api.get('/dashboard/nodes', { params })
}

export function getNodeDetail(name: string) {
  return api.get(`/dashboard/nodes/${name}`)
}

export function getPartitions() {
  return api.get('/dashboard/partitions')
}

export function getTrends() {
  return api.get('/dashboard/trends')
}
