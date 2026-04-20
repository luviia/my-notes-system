import request from '../utils/request'

export interface Note {
  ID: number
  Title: string
  Content: string
  UserID: number
  FolderID: number | null
  CreatedAt: string
  UpdatedAt: string
}

export interface NotePayload {
  title: string
  content: string
  folder_id?: number | null
}

export function getNotes(folderId?: number | null) {
  return request.get<{ notes: Note[] }>('/notes', {
    params: folderId ? { folder_id: folderId } : undefined,
  })
}

export function searchNotes(keyword: string) {
  return request.get<{ query: string; notes: Note[] }>('/notes/search', {
    params: { q: keyword },
  })
}

export function getBacklinks(id: number) {
  return request.get<{ backlinks: Note[] }>(`/notes/${id}/backlinks`)
}

export function createNote(data: NotePayload) {
  return request.post<{ message: string; note: Note }>('/notes', data)
}

export function updateNote(id: number, data: NotePayload) {
  return request.put<{ message: string; note: Note }>(`/notes/${id}`, data)
}

export function deleteNote(id: number) {
  return request.delete<{ message: string }>(`/notes/${id}`)
}
