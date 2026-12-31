import { Routes, Route, NavLink, Navigate } from 'react-router-dom'
import { useEffect } from 'react'
import Accounts from './routes/Accounts'
import Studio from './routes/Studio'
import Assets from './routes/Assets'
import Settings from './routes/Settings'
import { useStore } from './stores/useStore'
import { getWs } from './lib/ws'

export default function App() {
  const { load, loading } = useStore()

  useEffect(() => {
    load()
  }, [load])

  useEffect(() => {
    const ws = getWs()
    const unsub = ws.on(() => {
      // Kuota update dari backend — reload supaya UI sinkron
      load()
    })
    return unsub
  }, [load])

  return (
    <div className="min-h-screen flex flex-col">
      <Header />

      <main className="flex-1 px-4 py-6 pb-24 md:pb-6 max-w-6xl mx-auto w-full">
        <Routes>
          <Route path="/" element={<Navigate to="/accounts" replace />} />
          <Route path="/accounts" element={<Accounts />} />
          <Route path="/studio" element={<Studio />} />
          <Route path="/assets" element={<Assets />} />
          <Route path="/settings" element={<Settings />} />
        </Routes>
      </main>

      {loading && <LoadingBar />}
      <MobileNav />
    </div>
  )
}

function Header() {
  const { summary } = useStore()

  return (
    <header className="sticky top-0 z-40 border-b border-ink-800 bg-ink-950/95 backdrop-blur">
      <div className="max-w-6xl mx-auto px-4 py-3 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <img src="/icon.svg" alt="" className="w-8 h-8 rounded-lg" />
          <div>
            <h1 className="font-semibold text-sm leading-none">Muse Studio</h1>
            <p className="text-xs text-ink-400 mt-0.5">Kelola akun & konten</p>
          </div>
        </div>

        {summary && <SummaryPills summary={summary} />}
      </div>
    </header>
  )
}

function SummaryPills({ summary }: { summary: NonNullable<ReturnType<typeof useStore.getState>['summary']> }) {
  const pills = [
    { label: 'Siap', value: summary.ready, color: 'text-ok' },
    { label: 'Habis', value: summary.exhausted, color: 'text-bad' },
    { label: 'Stale', value: summary.stale, color: 'text-warn' },
  ]

  return (
    <div className="flex gap-2 text-xs">
      {pills.map((p) => (
        <div key={p.label} className="flex items-center gap-1.5 px-2 py-1 rounded-md bg-ink-900 border border-ink-800">
          <span className={`${p.color} font-mono font-semibold`}>{p.value}</span>
          <span className="text-ink-400">{p.label}</span>
        </div>
      ))}
    </div>
  )
}

function LoadingBar() {
  return (
    <div className="fixed top-0 left-0 right-0 h-0.5 bg-accent animate-pulse z-50" />
  )
}

const navItems = [
  { to: '/accounts', label: 'Akun', icon: AccountIcon },
  { to: '/studio', label: 'Studio', icon: StudioIcon },
  { to: '/assets', label: 'Hasil', icon: ImageIcon },
  { to: '/settings', label: 'Setting', icon: GearIcon },
]

function MobileNav() {
  return (
    <nav className="md:hidden fixed bottom-0 left-0 right-0 z-40 border-t border-ink-800 bg-ink-950/95 backdrop-blur">
      <div className="flex">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            className={({ isActive }) =>
              `flex-1 flex flex-col items-center gap-1 py-2.5 text-xs transition-colors ${
                isActive ? 'text-accent' : 'text-ink-400'
              }`
            }
          >
            <item.icon />
            {item.label}
          </NavLink>
        ))}
      </div>
    </nav>
  )
}

// --- Icons (inline SVG, no dependency) ---

function AccountIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
      <circle cx="9" cy="7" r="4" />
      <path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" />
    </svg>
  )
}

function StudioIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2" />
    </svg>
  )
}

function ImageIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <rect x="3" y="3" width="18" height="18" rx="2" />
      <circle cx="8.5" cy="8.5" r="1.5" />
      <polyline points="21 15 16 10 5 21" />
    </svg>
  )
}

function GearIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <circle cx="12" cy="12" r="3" />
      <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z" />
    </svg>
  )
}
