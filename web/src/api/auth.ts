import api from './index'

export function login(account: string, password: string, remember = false) {
  return api.post('/auth/login', { account, password, remember })
}

export function register(username: string, email: string, password: string) {
  return api.post('/auth/register', { username, email, password })
}

export function refreshToken(refreshToken: string) {
  return api.post('/auth/refresh', { refresh_token: refreshToken })
}

export function logout() {
  return api.post('/auth/logout')
}

export function getProfile() {
  return api.get('/user/profile')
}

export function updateProfile(data: { email?: string }) {
  return api.put('/user/profile', data)
}

export function changePassword(oldPassword: string, newPassword: string) {
  return api.put('/user/password', { old_password: oldPassword, new_password: newPassword })
}

export function updateSSHKey(sshPublicKey: string) {
  return api.put('/user/ssh-key', { ssh_public_key: sshPublicKey })
}
