import { useState, useEffect } from 'react'
import { promptsApi } from '../lib/api'
import { useStore } from '../stores/useStore'
import type { Prompt } from '../types'

const CATEGORIES = [
  { id: 'all', label: 'Semua' },
  { id: 'affiliate', label: 'Affiliate' },
  { id: 'hook', label: 'Hook' },
  { id: 'cta', label: 'CTA' },
  { id: 'review', label: 'Review' },
  { id: 'unboxing', label: 'Unboxing' },
]

export default function Studio() {
  const { accounts, activeId } = useStore()
  const [prompts, setPrompts] = useState<Prompt[]>([])
  const [category, setCategory] = useState('all')
  const [selected, setSelected] = useState<Prompt | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    promptsApi
      .list(category === 'all' ? undefined : category)
      .then((data) => setPrompts(data ?? []))
      .catch((e) => setError((e as Error).message))
      .finally(() => setLoading(false))
  }, [category])

  const activeAccount = (accounts ?? []).find((a) => a.id === activeId)

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-lg font-semibold">Studio</h2>
        <p className="text-sm text-ink-400 mt-0.5">
          Pilih prompt, generate konten
        </p>
      </div>

      {/* Active account indicator */}
      <div className="card p-3 flex items-center gap-3">
        <div className="w-2 h-2 rounded-full bg-ok shrink-0" />
        <div className="min-w-0 flex-1">
          <p className="text-sm">
            {activeAccount ? (
              <>
                Pakai: <span className="font-medium">{activeAccount.name}</span>
              </>
            ) : (
              <span className="text-ink-400">Belum ada akun aktif</span>
            )}
          </p>
        </div>
        {activeAccount?.tier && (
          <span className="badge bg-ink-800 text-ink-300 shrink-0">{activeAccount.tier}</span>
        )}
      </div>

      {/* Category filter */}
      <div className="flex gap-2 overflow-x-auto pb-2 -mx-4 px-4">
        {CATEGORIES.map((c) => (
          <button
            key={c.id}
            onClick={() => setCategory(c.id)}
            className={`shrink-0 px-3 py-1.5 rounded-lg text-sm font-medium transition-colors ${
              category === c.id
                ? 'bg-accent text-white'
                : 'bg-ink-800 text-ink-300 hover:bg-ink-700'
            }`}
          >
            {c.label}
          </button>
        ))}
      </div>

      {error && (
        <div className="card p-4 border-bad/30 bg-bad/5">
          <p className="text-sm text-bad">{error}</p>
        </div>
      )}

      {loading && (
        <div className="grid gap-3 md:grid-cols-2">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="card p-4 animate-pulse">
              <div className="h-4 bg-ink-800 rounded w-2/3" />
              <div className="h-3 bg-ink-800 rounded w-full mt-2" />
            </div>
          ))}
        </div>
      )}

      {!loading && prompts.length === 0 && (
        <div className="card p-12 text-center">
          <p className="text-ink-400 text-sm">Belum ada prompt di kategori ini.</p>
        </div>
      )}

      {!loading && prompts.length > 0 && (
        <div className="grid gap-3 md:grid-cols-2">
          {prompts.map((p) => (
            <PromptCard key={p.id} prompt={p} onSelect={() => setSelected(p)} />
          ))}
        </div>
      )}

      {selected && (
        <GenerateModal
          prompt={selected}
          accountName={activeAccount?.name ?? null}
          onClose={() => setSelected(null)}
        />
      )}
    </div>
  )
}

function PromptCard({ prompt, onSelect }: { prompt: Prompt; onSelect: () => void }) {
  return (
    <button onClick={onSelect} className="card p-4 text-left hover:border-accent transition-colors group">
      <div className="flex items-start justify-between gap-2 mb-2">
        <h3 className="font-medium text-sm group-hover:text-accent transition-colors">
          {prompt.title}
        </h3>
        {prompt.source === 'builtin' && (
          <span className="badge bg-ink-800 text-ink-400 shrink-0">built-in</span>
        )}
      </div>

      <p className="text-xs text-ink-400 line-clamp-2">{prompt.body}</p>

      <div className="flex items-center gap-3 mt-3 text-xs text-ink-500">
        <span className="badge bg-ink-800">{prompt.category}</span>
        {prompt.usageCount > 0 && (
          <span>dipakai {prompt.usageCount}x</span>
        )}
      </div>
    </button>
  )
}

function GenerateModal({
  prompt,
  accountName,
  onClose,
}: {
  prompt: Prompt
  accountName: string | null
  onClose: () => void
}) {
  const [vars, setVars] = useState<Record<string, string>>({})
  const [type, setType] = useState<'image' | 'video'>('image')
  const [generating, setGenerating] = useState(false)

  const varList = prompt.variables ?? []

  const submit = async () => {
    setGenerating(true)
    // TODO: call projectsApi.generate
    setTimeout(() => {
      setGenerating(false)
      onClose()
    }, 800)
  }

  return (
    <div className="fixed inset-0 z-50 flex items-end md:items-center justify-center bg-black/60 backdrop-blur-sm p-4" onClick={onClose}>
      <div className="card w-full max-w-lg p-5 space-y-4" onClick={(e) => e.stopPropagation()}>
        <div>
          <h3 className="font-semibold">{prompt.title}</h3>
          <p className="text-xs text-ink-400 mt-1">
            {accountName ? `Akun: ${accountName}` : 'Belum ada akun aktif'}
          </p>
        </div>

        <div>
          <label className="block text-xs text-ink-400 mb-1.5">Prompt</label>
          <textarea className="input text-xs resize-none" rows={4} defaultValue={prompt.body} readOnly />
        </div>

        {varList.length > 0 && (
          <div className="space-y-2">
            {varList.map((v) => (
              <div key={v}>
                <label className="block text-xs text-ink-400 mb-1">{v}</label>
                <input
                  className="input"
                  placeholder={v}
                  value={vars[v] ?? ''}
                  onChange={(e) => setVars((s) => ({ ...s, [v]: e.target.value }))}
                />
              </div>
            ))}
          </div>
        )}

        <div>
          <label className="block text-xs text-ink-400 mb-1.5">Jenis</label>
          <div className="flex gap-2">
            {(['image', 'video'] as const).map((t) => (
              <button
                key={t}
                onClick={() => setType(t)}
                className={`flex-1 py-2 rounded-lg text-xs font-medium transition-colors ${
                  type === t ? 'bg-accent text-white' : 'bg-ink-800 text-ink-300 hover:bg-ink-700'
                }`}
              >
                {t === 'image' ? 'Gambar' : 'Video'}
              </button>
            ))}
          </div>
        </div>

        <div className="flex gap-2 pt-2">
          <button onClick={onClose} className="btn-ghost flex-1">
            Batal
          </button>
          <button onClick={submit} disabled={generating} className="btn-primary flex-1">
            {generating ? 'Generating...' : 'Generate'}
          </button>
        </div>
      </div>
    </div>
  )
}
