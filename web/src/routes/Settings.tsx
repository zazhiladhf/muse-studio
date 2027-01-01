import { useState, useEffect } from 'react'
import { proxiesApi, systemApi } from '../lib/api'
import type { Proxy } from '../types'

export default function Settings() {
  const [proxies, setProxies] = useState<Proxy[]>([])
  const [showAdd, setShowAdd] = useState(false)
  const [health, setHealth] = useState<string>('—')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      proxiesApi.list().catch(() => [] as Proxy[]),
      systemApi.health().catch(() => null),
    ])
      .then(([p, h]) => {
        setProxies(p ?? [])
        setHealth(h?.status === 'ok' ? 'OK' : '—')
      })
      .finally(() => setLoading(false))
  }, [])

  const exportBackup = async () => {
    const blob = await systemApi.exportBackup()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `muse-studio-backup-${Date.now()}.zip`
    a.click()
    URL.revokeObjectURL(url)
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-lg font-semibold">Setting</h2>
        <p className="text-sm text-ink-400 mt-0.5">
          Proxy, backup, dan konfigurasi
        </p>
      </div>

      {/* Status */}
      <div className="card p-4">
        <h3 className="text-sm font-medium mb-3">Status backend</h3>
        <div className="flex items-center gap-2 text-sm">
          <div className={`w-2 h-2 rounded-full ${health === 'OK' ? 'bg-ok' : 'bg-bad'}`} />
          <span className="text-ink-300">{health === 'OK' ? 'Backend jalan' : 'Backend tidak merespons'}</span>
        </div>
      </div>

      {/* Proxies */}
      <div className="card p-4">
        <div className="flex items-center justify-between mb-3">
          <div>
            <h3 className="text-sm font-medium">Proxy</h3>
            <p className="text-xs text-ink-400 mt-0.5">{proxies.length} proxy terdaftar</p>
          </div>
          <button onClick={() => setShowAdd(true)} className="btn-ghost text-xs">
            + Tambah
          </button>
        </div>

        {loading && (
          <div className="space-y-2">
            {[1, 2].map((i) => (
              <div key={i} className="h-12 bg-ink-800 rounded-lg animate-pulse" />
            ))}
          </div>
        )}

        {!loading && proxies.length === 0 && (
          <p className="text-sm text-ink-400 py-4 text-center">
            Belum ada proxy. Tambahkan untuk bypass regional block.
          </p>
        )}

        {!loading && proxies.length > 0 && (
          <div className="space-y-2">
            {proxies.map((p) => (
              <ProxyRow key={p.id} proxy={p} onRemove={() => proxiesApi.remove(p.id)} />
            ))}
          </div>
        )}
      </div>

      {/* Backup */}
      <div className="card p-4">
        <h3 className="text-sm font-medium mb-1">Backup</h3>
        <p className="text-xs text-ink-400 mb-3">
          Export semua akun, prompt, dan hasil ke file zip.
        </p>
        <button onClick={exportBackup} className="btn-ghost text-xs">
          Export backup
        </button>
      </div>

      {/* Info */}
      <div className="card p-4">
        <h3 className="text-sm font-medium mb-2">Tentang</h3>
        <div className="text-xs text-ink-400 space-y-1">
          <p>Muse Studio v0.2</p>
          <p>Backend: Go + chi + SQLite</p>
          <p>Frontend: React + Vite + Tailwind</p>
          <p>Deploy: Docker + Caddy</p>
        </div>
      </div>

      {showAdd && <AddProxyModal onClose={() => setShowAdd(false)} onAdd={() => {
        proxiesApi.list().then(setProxies)
        setShowAdd(false)
      }} />}
    </div>
  )
}

function ProxyRow({ proxy, onRemove }: { proxy: Proxy; onRemove: () => void }) {
  const unhealthy = proxy.consecutiveFailures >= 3

  return (
    <div className="flex items-center gap-3 p-2.5 rounded-lg bg-ink-850 border border-ink-800">
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <span className="text-sm font-medium truncate">{proxy.name}</span>
          {unhealthy && <span className="badge bg-bad/10 text-bad">unhealthy</span>}
          {proxy.region && (
            <span className="badge bg-ink-800 text-ink-400">{proxy.region}</span>
          )}
        </div>
        <p className="text-xs text-ink-500 font-mono mt-0.5 truncate">
          {proxy.host}:{proxy.port}
        </p>
      </div>

      {proxy.latencyMs !== null && (
        <span className={`text-xs font-mono shrink-0 ${
          proxy.latencyMs < 200 ? 'text-ok' : proxy.latencyMs < 500 ? 'text-warn' : 'text-bad'
        }`}>
          {proxy.latencyMs}ms
        </span>
      )}

      <button
        onClick={onRemove}
        className="p-1.5 rounded-md hover:bg-ink-800 text-ink-400 hover:text-bad shrink-0"
      >
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <polyline points="3 6 5 6 21 6" />
          <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
        </svg>
      </button>
    </div>
  )
}

function AddProxyModal({
  onClose,
  onAdd,
}: {
  onClose: () => void
  onAdd: () => void
}) {
  const [name, setName] = useState('')
  const [host, setHost] = useState('')
  const [port, setPort] = useState('')
  const [region, setRegion] = useState('')
  const [saving, setSaving] = useState(false)

  const submit = async () => {
    if (!name.trim() || !host.trim() || !port.trim()) return
    setSaving(true)
    try {
      await proxiesApi.create({
        name: name.trim(),
        host: host.trim(),
        port: parseInt(port, 10),
        region: region.trim() || undefined,
      })
      onAdd()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-end md:items-center justify-center bg-black/60 backdrop-blur-sm p-4" onClick={onClose}>
      <div className="card w-full max-w-md p-5 space-y-4" onClick={(e) => e.stopPropagation()}>
        <h3 className="font-semibold">Tambah proxy</h3>

        <div>
          <label className="block text-xs text-ink-400 mb-1.5">Nama</label>
          <input className="input" placeholder="Proxy SG 1" value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </div>

        <div className="grid grid-cols-3 gap-2">
          <div className="col-span-2">
            <label className="block text-xs text-ink-400 mb-1.5">Host</label>
            <input className="input font-mono text-xs" placeholder="proxy.example.com" value={host} onChange={(e) => setHost(e.target.value)} />
          </div>
          <div>
            <label className="block text-xs text-ink-400 mb-1.5">Port</label>
            <input className="input font-mono text-xs" placeholder="8080" value={port} onChange={(e) => setPort(e.target.value)} />
          </div>
        </div>

        <div>
          <label className="block text-xs text-ink-400 mb-1.5">Region (opsional)</label>
          <input className="input" placeholder="SG" value={region} onChange={(e) => setRegion(e.target.value)} />
        </div>

        <div className="flex gap-2 pt-2">
          <button onClick={onClose} className="btn-ghost flex-1">Batal</button>
          <button onClick={submit} disabled={saving || !name.trim() || !host.trim() || !port.trim()} className="btn-primary flex-1">
            {saving ? 'Menyimpan...' : 'Tambah'}
          </button>
        </div>
      </div>
    </div>
  )
}
