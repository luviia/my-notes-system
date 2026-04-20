import request from '../utils/request'

export interface AdminUser {
  id: number
  username: string
  role: string
  created_at: string
}

export interface AdminUsersResponse {
  total: number
  current_admin_id: number
  users: AdminUser[]
}

export function getAdminUsers() {
  return request.get<AdminUsersResponse>('/admin/users')
}

export function deleteAdminUser(id: number) {
  return request.delete<{ message: string }>(`/admin/users/${id}`)
}

export function resetAdminUserPassword(id: number, newPassword: string) {
  return request.put<{ message: string }>(`/admin/users/${id}/password`, {
    new_password: newPassword,
  })
}
