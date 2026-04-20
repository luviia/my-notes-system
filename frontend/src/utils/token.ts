const TOKEN_KEY = 'notes_token'
const ROLE_KEY = 'notes_role'
const USERNAME_KEY = 'notes_username'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) ?? ''
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function removeToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

export function getRole(): string {
  return localStorage.getItem(ROLE_KEY) ?? ''
}

export function setRole(role: string): void {
  localStorage.setItem(ROLE_KEY, role)
}

export function removeRole(): void {
  localStorage.removeItem(ROLE_KEY)
}

export function getUsername(): string {
  return localStorage.getItem(USERNAME_KEY) ?? ''
}

export function setUsername(username: string): void {
  localStorage.setItem(USERNAME_KEY, username)
}

export function removeUsername(): void {
  localStorage.removeItem(USERNAME_KEY)
}

export function clearSession(): void {
  removeToken()
  removeRole()
  removeUsername()
}
