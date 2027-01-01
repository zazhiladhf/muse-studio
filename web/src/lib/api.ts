import type { Account, Proxy, Prompt, Project, Asset, QuotaSummary, QuotaSnapshot } from '../types'

const BASE = '/api'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...init?.headers,
    },
  })

  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error || `HTTP ${res.status}`)
  }

  if (res.status === 204) return undefined as T
  return res.json()
}

// --- Accounts ---

export const accountsApi = {
  list: () => request<Account[]>('/accounts'),

  get: (id: string) => request<Account>(`/accounts/${id}`),

  create: (data: {
    name: string
    email?: string
    accessToken: string
    apiKey?: string
    authMethod?: string
    proxyId?: string
  }) =>
    request<Account>('/accounts', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: string, data: Partial<{ name: string; proxyId: string; accessToken: string; apiKey: string }>) =>
    request<Account>(`/accounts/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  remove: (id: string) => request<void>(`/accounts/${id}`, { method: 'DELETE' }),

  activate: (id: string) =>
    request<{ active: string }>(`/accounts/${id}/activate`, { method: 'POST' }),

  refresh: (id: string) => request<QuotaSnapshot>(`/accounts/${id}/refresh`, { method: 'POST' }),

  quotaSummary: () => request<QuotaSummary>('/accounts/quota-summary'),
}

// --- Proxies ---

export const proxiesApi = {
  list: () => request<Proxy[]>('/proxies'),

  create: (data: { name: string; host: string; port: number; username?: string; password?: string; region?: string }) =>
    request<Proxy>('/proxies', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: string, data: Partial<{ name: string; host: string; port: number; isActive: boolean }>) =>
    request<Proxy>(`/proxies/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  remove: (id: string) => request<void>(`/proxies/${id}`, { method: 'DELETE' }),

  check: (id: string) => request<{ latencyMs: number }>(`/proxies/${id}/check`, { method: 'POST' }),

  health: () => request<Proxy[]>('/proxies/health'),
}

// --- Prompts ---

export const promptsApi = {
  list: (category?: string) =>
    request<Prompt[]>(`/prompts${category ? `?category=${category}` : ''}`),

  get: (id: string) => request<Prompt>(`/prompts/${id}`),

  create: (data: { title: string; body: string; category: string; variables?: string[] }) =>
    request<Prompt>('/prompts', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: string, data: Partial<{ title: string; body: string; category: string; variables: string[] }>) =>
    request<Prompt>(`/prompts/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  remove: (id: string) => request<void>(`/prompts/${id}`, { method: 'DELETE' }),

  use: (id: string) => request<void>(`/prompts/${id}/use`, { method: 'POST' }),

  categories: () => request<string[]>('/prompts/categories'),
}

// --- Projects ---

export const projectsApi = {
  list: () => request<Project[]>('/projects'),

  get: (id: string) => request<Project>(`/projects/${id}`),

  create: (data: { name: string; description?: string; accountId?: string; promptId?: string }) =>
    request<Project>('/projects', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: string, data: Partial<{ name: string; description: string; status: string }>) =>
    request<Project>(`/projects/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  remove: (id: string) => request<void>(`/projects/${id}`, { method: 'DELETE' }),

  assets: (id: string) => request<Asset[]>(`/projects/${id}/assets`),

  generate: (id: string, data: { type: 'image' | 'video'; prompt: string }) =>
    request<Asset>(`/projects/${id}/generate`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
}

// --- Assets ---

export const assetsApi = {
  list: (projectId?: string) =>
    request<Asset[]>(`/assets${projectId ? `?project=${projectId}` : ''}`),

  get: (id: string) => request<Asset>(`/assets/${id}`),

  update: (id: string, data: Partial<{ rating: number; postedUrl: string }>) =>
    request<Asset>(`/assets/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  remove: (id: string) => request<void>(`/assets/${id}`, { method: 'DELETE' }),

  fileUrl: (id: string) => `/api/assets/${id}/file`,
  thumbUrl: (id: string) => `/api/assets/${id}/thumbnail`,
}

// --- Auth (device flow) ---

export const authApi = {
  start: () =>
    request<{
      deviceCode: string
      userCode: string
      verificationUri: string
      verificationUriComplete: string
      expiresIn: number
      interval: number
    }>('/auth/device/start', { method: 'POST' }),

  poll: (deviceCode: string, name?: string) =>
    request<{ status: 'pending' | 'approved'; account?: Account }>(
      '/auth/device/poll',
      { method: 'POST', body: JSON.stringify({ deviceCode, name }) },
    ),
}

// --- System ---

export const systemApi = {
  health: () => request<{ status: string; time: number }>('/health'),
  exportBackup: () => request<Blob>('/backup/export', { method: 'POST' }),
  importBackup: (file: File) => {
    const form = new FormData()
    form.append('file', file)
    return fetch('/api/backup/import', { method: 'POST', body: form }).then((r) => r.json())
  },
}
