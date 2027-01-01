import { useState } from 'react'
import { useStore } from '../stores/useStore'
import { authApi } from '../lib/api'
import type { Account } from '../types'

export default function Accounts() {
  const { accounts, activeId, loading, error, activate, refresh, remove, add, load } = useStore()
  const [showAdd, setShowAdd] = useState(false)
  const accs = accounts ?? []

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold">Akun Muse</h2>
          <p className="text-sm text-ink-400 mt-0.5">
            {accs.length} akun terdaftar
          </p>
        </div>
        <button onClick={() => setShowAdd(true)} className="btn-primary">
          + Tambah
        </button>
      </div>

      {error && (
        <div className="card p-4 border-bad/30 bg-bad/5">
          <p className="text-sm text-bad">{error}</p>
          <button onClick={load} className="btn-ghost mt-3 text-xs">
            Coba lagi
          </button>
        </div>
      )}

      {loading && accs.length === 0 && (
        <div className="space-y-3">
          {[1, 2, 3].map((i) => (
            <div key={i} className="card p-4 animate-pulse">
              <div className="h-4 bg-ink-800 rounded w-1/3" />
              <div className="h-3 bg-ink-800 rounded w-1/2 mt-2" />
            </div>
          ))}
        </div>
      )}

      {accs.length === 0 && !loading && (
        <EmptyState onAdd={() => setShowAdd(true)} />
      )}

      {accs.length > 0 && (
        <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
          {accs.map((a) => (
            <AccountCard
              key={a.id}
              account={a}
              isActive={a.id === activeId}
              onActivate={() => activate(a.id)}
              onRefresh={() => refresh(a.id)}
              onRemove={() => remove(a.id)}
            />
          ))}
        </div>
      )}

      {showAdd && <AddAccountModal onClose={() => setShowAdd(false)} onAdd={add} />}
    </div>
  )
}

function AccountCard({
  account,
  isActive,
  onActivate,
  onRefresh,
  onRemove,
}: {
  account: Account
  isActive: boolean
  onActivate: () => void
  onRefresh: () => void
  onRemove: () => void
}) {
  const [confirmRemove, setConfirmRemove] = useState(false)

  return (
    <div
      className={`card p-4 transition-colors ${
        isActive ? 'border-accent ring-1 ring-accent-muted' : ''
      }`}
    >
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h3 className="font-medium truncate">{account.name}</h3>
            {isActive && (
              <span className="badge bg-accent-muted text-accent shrink-0">Aktif</span>
            )}
          </div>
          {account.email && (
            <p className="text-xs text-ink-400 truncate mt-0.5">{account.email}</p>
          )}
        </div>

        <div className="flex gap-1 shrink-0">
          <button
            onClick={onRefresh}
            title="Refresh kuota"
            className="p-1.5 rounded-md hover:bg-ink-800 text-ink-400 hover:text-ink-200"
          >
            <RefreshIcon />
          </button>
          {confirmRemove ? (
            <button
              onClick={onRemove}
              className="p-1.5 rounded-md bg-bad/10 text-bad text-xs"
            >
              Hapus?
            </button>
          ) : (
            <button
              onClick={() => setConfirmRemove(true)}
              title="Hapus"
              className="p-1.5 rounded-md hover:bg-ink-800 text-ink-400 hover:text-bad"
            >
              <TrashIcon />
            </button>
          )}
        </div>
      </div>

      <QuotaDisplay account={account} />

      {!isActive && (
        <button onClick={onActivate} className="btn-ghost w-full mt-3 text-xs">
          Gunakan akun ini
        </button>
      )}
    </div>
  )
}

function QuotaDisplay({ account }: { account: Account }) {
  const weekly = account.quotaWeeklyPct
  const isStale = !account.quotaCheckedAt ||
    Date.now() / 1000 - account.quotaCheckedAt > 300

  if (weekly === null) {
    return (
      <div className="mt-3 text-xs text-ink-400">
        <span className="badge bg-ink-800">Belum ada data</span>
      </div>
    )
  }

  const remaining = Math.max(0, 100 - weekly)
  const color = remaining > 30 ? 'bg-ok' : remaining > 10 ? 'bg-warn' : 'bg-bad'

  return (
    <div className="mt-3">
      <div className="flex items-center justify-between text-xs mb-1.5">
        <span className="text-ink-400">
          Kuota mingguan
          {isStale && <span className="text-warn ml-1">· perlu refresh</span>}
        </span>
        <span className="font-mono">{remaining}% sisa</span>
      </div>

      <div className="h-1.5 bg-ink-800 rounded-full overflow-hidden">
        <div
          className={`h-full ${color} transition-all`}
          style={{ width: `${remaining}%` }}
        />
      </div>

      {account.quotaWeeklyResetsAt && (
        <p className="text-xs text-ink-500 mt-1.5">
          Reset {formatCountdown(account.quotaWeeklyResetsAt)}
        </p>
      )}
    </div>
  )
}

function formatCountdown(unix: number): string {
  const diff = unix - Date.now() / 1000
  if (diff <= 0) return 'sekarang'

  const days = Math.floor(diff / 86400)
  const hours = Math.floor((diff % 86400) / 3600)
  const mins = Math.floor((diff % 3600) / 60)

  if (days > 0) return `${days}h ${hours}j`
  if (hours > 0) return `${hours}j ${mins}m`
  return `${mins}m`
}

function EmptyState({ onAdd }: { onAdd: () => void }) {
  return (
    <div className="card p-12 text-center">
      <div className="w-16 h-16 mx-auto mb-4 rounded-xl bg-ink-800 flex items-center justify-center">
        <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-ink-500">
          <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
          <circle cx="9" cy="7" r="4" />
          <path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" />
        </svg>
      </div>
      <h3 className="font-medium mb-1">Belum ada akun</h3>
      <p className="text-sm text-ink-400 mb-4">
        Tambahkan akun Muse pertama untuk mulai.
      </p>
      <button onClick={onAdd} className="btn-primary">
        Tambah akun
      </button>
    </div>
  )
}

function AddAccountModal({
  onClose,
  onAdd,
}: {
  onClose: () => void
  onAdd: (data: { name: string; accessToken: string; authMethod?: string }) => Promise<void>
}) {
  const [tab, setTab] = useState<'device' | 'token'>('device')
  const [name, setName] = useState('')
  const [token, setToken] = useState('')
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  // Device flow state
  const [deviceCode, setDeviceCode] = useState<string | null>(null)
  const [userCode, setUserCode] = useState<string | null>(null)
  const [verifyUrl, setVerifyUrl] = useState<string | null>(null)
  const [polling, setPolling] = useState(false)

  const submitToken = async () => {
    if (!name.trim() || !token.trim()) return
    setSaving(true)
    setErr(null)
    try {
      await onAdd({ name: name.trim(), accessToken: token.trim(), authMethod: 'apikey' })
      onClose()
    } catch (e) {
      setErr((e as Error).message)
    } finally {
      setSaving(false)
    }
  }

  const startDeviceFlow = async () => {
    setSaving(true)
    setErr(null)
    try {
      const res = await authApi.start()
      setDeviceCode(res.deviceCode)
      setUserCode(res.userCode)
      setVerifyUrl(res.verificationUriComplete || res.verificationUri)
      // Auto-open verification URL
      window.open(verifyUrl || '', '_blank')
      // Start polling
      setPolling(true)
      pollDevice(res.deviceCode)
    } catch (e) {
      setErr((e as Error).message)
    } finally {
      setSaving(false)
    }
  }

  const pollDevice = (code: string) => {
    const interval = setInterval(async () => {
      try {
        const res = await authApi.poll(code, name.trim() || undefined)
        if (res.status === 'approved' && res.account) {
          clearInterval(interval)
          setPolling(false)
          onClose()
        }
      } catch {
        // Network error — keep polling
      }
    }, 3000)

    // Timeout after 5 minutes
    setTimeout(() => clearInterval(interval), 300000)
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-end md:items-center justify-center bg-black/60 backdrop-blur-sm p-4"
      onClick={onClose}
    >
      <div
        className="card w-full max-w-md p-5 space-y-4"
        onClick={(e) => e.stopPropagation()}
      >
        <h3 className="font-semibold">Tambah akun</h3>

        {/* Tabs */}
        <div className="flex gap-1 p-1 bg-ink-800 rounded-lg">
          {(['device', 'token'] as const).map((t) => (
            <button
              key={t}
              onClick={() => { setTab(t); setDeviceCode(null); setPolling(false) }}
              className={`flex-1 py-1.5 rounded-md text-xs font-medium transition-colors ${
                tab === t
                  ? 'bg-ink-600 text-white'
                  : 'text-ink-400 hover:text-ink-200'
              }`}
            >
              {t === 'device' ? 'Login email' : 'Paste token'}
            </button>
          ))}
        </div>

        {/* Name field (shared) */}
        <div>
          <label className="block text-xs text-ink-400 mb-1.5">Nama</label>
          <input
            className="input"
            placeholder="Akun Testing 1"
            value={name}
            onChange={(e) => setName(e.target.value)}
            autoFocus
          />
        </div>

        {tab === 'device' ? (
          <>
            {!deviceCode ? (
              <button
                onClick={startDeviceFlow}
                disabled={saving || !name.trim()}
                className="btn-primary w-full"
              >
                {saving ? 'Membuka...' : 'Login dengan Meta'}
              </button>
            ) : (
              <div className="space-y-3">
                <div className="card p-4 bg-accent/5 border-accent/20 text-center">
                  <p className="text-xs text-ink-400 mb-1">Kode verifikasi</p>
                  <p className="text-2xl font-mono font-bold tracking-widest text-accent">
                    {userCode}
                  </p>
                  <p className="text-xs text-ink-400 mt-2">
                    Buka link di bawah, login, lalu masukkan kode ini
                  </p>
                </div>

                {verifyUrl && (
                  <a
                    href={verifyUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="block text-center text-xs text-accent underline"
                  >
                    {verifyUrl}
                  </a>
                )}

                {polling && (
                  <div className="flex items-center justify-center gap-2 text-xs text-ink-400">
                    <div className="w-3 h-3 border-2 border-accent border-t-transparent rounded-full animate-spin" />
                    Menunggu approval...
                  </div>
                )}
              </div>
            )}
          </>
        ) : (
          <>
            <div>
              <label className="block text-xs text-ink-400 mb-1.5">Access token</label>
              <textarea
                className="input font-mono text-xs resize-none"
                rows={3}
                placeholder="tempel token dari Muse..."
                value={token}
                onChange={(e) => setToken(e.target.value)}
              />
            </div>

            <button
              onClick={submitToken}
              disabled={saving || !name.trim() || !token.trim()}
              className="btn-primary w-full"
            >
              {saving ? 'Menyimpan...' : 'Tambah'}
            </button>
          </>
        )}

        {err && <p className="text-xs text-bad">{err}</p>}
      </div>
    </div>
  )
}

function RefreshIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <polyline points="23 4 23 10 17 10" />
      <polyline points="1 20 1 14 7 14" />
      <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15" />
    </svg>
  )
}

function TrashIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <polyline points="3 6 5 6 21 6" />
      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
    </svg>
  )
}
