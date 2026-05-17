import request from '../utils/request'

export interface Asset {
  id: number
  note_id: number | null
  file_name: string
  content_type: string
  size: number
  url: string
  markdown: string
  created_at: string
}

export function uploadAsset(file: File, noteId?: number | null) {
  const formData = new FormData()
  formData.append('file', file)
  if (noteId) {
    formData.append('note_id', String(noteId))
  }

  return request.post<{ message: string; asset: Asset }>('/assets', formData)
}

export function deleteAsset(id: number) {
  return request.delete<{ message: string }>(`/assets/${id}`)
}
