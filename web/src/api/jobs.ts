import api from './index'

export function getJobs(params?: { page?: number; page_size?: number; user?: string }) {
  return api.get('/jobs', { params })
}

export function submitJob(data: {
  script_content: string
  partition?: string
  nodes?: number
  cpu?: number
  memory?: string
  walltime?: string
  gpu?: number
  job_name?: string
  output_path?: string
}) {
  return api.post('/jobs', data)
}

export function getJobDetail(id: string) {
  return api.get(`/jobs/${id}`)
}

export function getJobOutput(id: string) {
  return api.get(`/jobs/${id}/output`)
}

export function cancelJob(id: string) {
  return api.delete(`/jobs/${id}`)
}

export function batchOp(action: string, jobIds: string[]) {
  return api.post('/jobs/batch', { action, job_ids: jobIds })
}

// Job Templates
export function getTemplates() {
  return api.get('/job-templates')
}

export function createTemplate(data: any) {
  return api.post('/job-templates', data)
}

export function updateTemplate(id: number, data: any) {
  return api.put(`/job-templates/${id}`, data)
}

export function deleteTemplate(id: number) {
  return api.delete(`/job-templates/${id}`)
}
