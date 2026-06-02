import api from './index'

export interface LoginResponse {
  token: string
  user: {
    id: number
    username: string
    role: number
  }
}

export interface UserInfo {
  id: number
  username: string
  role: number
}

export function login(username: string, password: string): Promise<LoginResponse> {
  return api.post('/auth/login', { username, password })
}

export function getMe(): Promise<UserInfo> {
  return api.get('/auth/me')
}
