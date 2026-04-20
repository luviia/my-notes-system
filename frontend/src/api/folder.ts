import request from '../utils/request'

export interface FolderNode {
  id: number
  name: string
  parent_id: number | null
  children: FolderNode[]
}

export interface Folder {
  id: number
  name: string
  parent_id: number | null
}

export function getFolders() {
  return request.get<{ folders: FolderNode[] }>('/folders')
}

export function createFolder(data: { name: string; parent_id?: number | null }) {
  return request.post<{ message: string; folder: Folder }>('/folders', data)
}

export function moveFolder(id: number, data: { parent_id?: number | null }) {
  return request.patch<{ message: string; folder: Folder }>(`/folders/${id}/move`, data)
}

export function deleteFolder(id: number) {
  return request.delete<{ message: string }>(`/folders/${id}`)
}
