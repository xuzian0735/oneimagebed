import api from './index'
import type { ImageItem } from './images'
import type { UserInfo } from './auth'

export interface DashboardStats {
  total_images: number
  total_users: number
  total_storage_used: number
  onedrive_total: number
  onedrive_used: number
  recent_uploads: { date: string; count: number }[]
}

export interface UserItem extends UserInfo {
  storage_used: number
  storage_limit: number
  disabled: boolean
  created_at: string
  updated_at: string
}

export function getStats(): Promise<DashboardStats> {
  return api.get('/admin/stats')
}

export function getAllImages(params: Record<string, any> = {}): Promise<{ content: ImageItem[]; total: number }> {
  return api.get('/admin/images', { params })
}

export function deleteAnyImage(id: number): Promise<void> {
  return api.delete(`/admin/images/${id}`)
}

export function getUsers(page: number = 1, perPage: number = 20): Promise<{ content: UserItem[]; total: number }> {
  return api.get('/admin/users', { params: { page, per_page: perPage } })
}

export function createUser(data: { username: string; password: string; role?: number; storage_limit?: number }): Promise<UserItem> {
  return api.post('/admin/users', data)
}

export function updateUser(id: number, data: Record<string, any>): Promise<void> {
  return api.put(`/admin/users/${id}`, data)
}

export function deleteUser(id: number): Promise<void> {
  return api.delete(`/admin/users/${id}`)
}

export function getSettings(): Promise<Record<string, string>> {
  return api.get('/admin/settings')
}

export function updateSettings(settings: Record<string, string>): Promise<void> {
  return api.put('/admin/settings', settings)
}

export function getOneDriveAuthURL(): Promise<{ url: string }> {
  return api.get('/admin/onedrive/auth-url')
}

export function oneDriveCallback(code: string): Promise<void> {
  return api.post('/admin/onedrive/callback', { code })
}

export function getOneDriveStatus(): Promise<{ configured: boolean; has_client_id: boolean }> {
  return api.get('/admin/onedrive/status')
}
