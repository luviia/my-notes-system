import request from '../utils/request'

export interface LoginPayload {
  username: string
  password: string
}

export interface LoginResponse {
  message: string
  token: string
  role: string
  username: string
}

export function login(data: LoginPayload) {
  return request.post<LoginResponse>('/login', data)
}

export function register(data: LoginPayload) {
  return request.post<{ message: string }>('/register', data)
}
