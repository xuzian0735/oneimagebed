import api from './index'

export interface ImageItem {
  id: number
  user_id: number
  filename: string
  original_name: string
  size: number
  mime_type: string
  width: number
  height: number
  thumbnail_url: string
  direct_url: string
  created_at: string
}

export interface LinkFormats {
  url: string
  markdown: string
  bbcode: string
  html: string
  direct: string
}

export interface UploadResult {
  image: ImageItem
  links: LinkFormats
}

export interface PageData<T> {
  content: T[]
  total: number
}

export function uploadImage(file: File, onProgress?: (pct: number) => void): Promise<UploadResult> {
  const formData = new FormData()
  formData.append('file', file)

  return api.post('/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: (e) => {
      if (e.total && onProgress) {
        onProgress(Math.round((e.loaded / e.total) * 100))
      }
    },
  })
}

export function getImages(page: number = 1, perPage: number = 20): Promise<PageData<ImageItem>> {
  return api.get('/images', { params: { page, per_page: perPage } })
}

export function getImage(id: number): Promise<{ image: ImageItem; links: LinkFormats }> {
  return api.get(`/images/${id}`)
}

export function deleteImage(id: number): Promise<void> {
  return api.delete(`/images/${id}`)
}

export function batchDeleteImages(ids: number[]): Promise<void> {
  return api.post('/images/batch-delete', { ids })
}
