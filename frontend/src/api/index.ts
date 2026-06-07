import axios from 'axios'
import { ElMessage } from 'element-plus'

const api = axios.create({
  baseURL: '/api',
  timeout: 120000, // 2min for large uploads
})

// Request interceptor: attach JWT token
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Response interceptor: parse uniform response envelope
api.interceptors.response.use(
  (response) => {
    const body = response.data
    if (body.code !== 200) {
      const msg = body.message || 'Unknown error'
      ElMessage.error(msg)
      return Promise.reject(new Error(msg))
    }
    return body.data
  },
  (error) => {
    const msg = error.response?.data?.message || error.message || 'Network error'
    ElMessage.error(msg)
    return Promise.reject(error)
  }
)

export default api
