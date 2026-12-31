// Tipe yang mencerminkan response Go backend.
// Jaga sinkron dengan internal/api/handlers.go

export interface Account {
  id: string
  name: string
  email: string | null
  tier: string | null

  accessToken: string
  apiKey: string | null
  authMethod: 'device' | 'apikey'
  proxyId: string | null

  quotaWindowPct: number | null
  quotaWindowResetsAt: number | null
  quotaWeeklyPct: number | null
  quotaWeeklyResetsAt: number | null
  quotaCheckedAt: number | null

  isActive: boolean
  lastUsedAt: number | null
  createdAt: number
  updatedAt: number
}

export interface Proxy {
  id: string
  name: string
  host: string
  port: number
  username: string | null
  password: string | null
  region: string | null

  isActive: boolean
  lastCheckAt: number | null
  latencyMs: number | null
  consecutiveFailures: number
  createdAt: number
}

export interface Prompt {
  id: string
  title: string
  body: string
  category: string
  source: 'builtin' | 'user'
  variables: string[] | null

  usageCount: number
  avgRating: number | null
  lastUsedAt: number | null
  createdAt: number
  updatedAt: number | null
}

export interface Project {
  id: string
  name: string
  description: string | null
  accountId: string | null
  promptId: string | null
  status: 'drafting' | 'generating' | 'done' | 'archived'
  createdAt: number
  updatedAt: number
}

export interface Asset {
  id: string
  projectId: string | null
  accountId: string | null
  promptId: string | null

  type: 'image' | 'video'
  filename: string
  mime: string
  sizeBytes: number
  storagePath: string
  thumbnailPath: string | null

  rating: number | null
  postedAt: number | null
  postedUrl: string | null
  createdAt: number
}

export interface QuotaSummary {
  total: number
  ready: number
  exhausted: number
  stale: number
  needsCheck: number
}

export interface QuotaSnapshot {
  tierName: string
  windowPct: number | null
  windowResetsAt: number | null
  weeklyPct: number | null
  weeklyResetsAt: number | null
}
