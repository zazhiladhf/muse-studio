import { useState, useEffect } from 'react'
import { assetsApi } from '../lib/api'
import type { Asset } from '../types'

export default function Assets() {
  const [assets, setAssets] = useState<Asset[]>([])
  const [filter, setFilter] = useState<'all' | 'image' | 'video'>('all')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    // Backend belum serve list global assets — stub.
    // Saat API siap: setAssets(await assetsApi.list())
    setAssets([])
    setError(null)
    setLoading(false)
  }, [])

  const filtered = assets.filter((a) => filter === 'all' || a.type === filter)

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-lg font-semibold">Hasil Generate</h2>
        <p className="text-sm text-ink-400 mt-0.5">
          {assets.length} asset tersimpan
        </p>
      </div>

      <div className="flex gap-2">
        {(['all', 'image', 'video'] as const).map((f) => (
          <button
            key={f}
            onClick={() => setFilter(f)}
            className={`px-3 py-1.5 rounded-lg text-sm font-medium transition-colors ${
              filter === f ? 'bg-accent text-white' : 'bg-ink-800 text-ink-300 hover:bg-ink-700'
            }`}
          >
            {f === 'all' ? 'Semua' : f === 'image' ? 'Gambar' : 'Video'}
          </button>
        ))}
      </div>

      {error && (
        <div className="card p-4 border-bad/30 bg-bad/5">
          <p className="text-sm text-bad">{error}</p>
        </div>
      )}

      {loading && (
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3">
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <div key={i} className="aspect-square bg-ink-800 rounded-xl animate-pulse" />
          ))}
        </div>
      )}

      {!loading && filtered.length === 0 && (
        <div className="card p-12 text-center">
          <p className="text-ink-400 text-sm">Belum ada hasil generate.</p>
          <p className="text-ink-500 text-xs mt-1">
            Buka Studio dan generate konten pertama.
          </p>
        </div>
      )}

      {!loading && filtered.length > 0 && (
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3">
          {filtered.map((a) => (
            <AssetTile key={a.id} asset={a} />
          ))}
        </div>
      )}
    </div>
  )
}

function AssetTile({ asset }: { asset: Asset }) {
  const [rating, setRating] = useState(asset.rating)

  const rate = (n: number) => {
    setRating(n)
    assetsApi.update(asset.id, { rating: n }).catch(() => {})
  }

  return (
    <div className="card overflow-hidden group">
      <div className="aspect-square bg-ink-800 relative">
        {asset.type === 'image' ? (
          <img
            src={assetsApi.thumbUrl(asset.id)}
            alt={asset.filename}
            className="w-full h-full object-cover"
            loading="lazy"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center">
            <VideoIcon />
          </div>
        )}

        <div className="absolute inset-0 bg-black/60 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
          <a
            href={assetsApi.fileUrl(asset.id)}
            target="_blank"
            rel="noreferrer"
            className="btn-primary text-xs"
          >
            Buka
          </a>
        </div>
      </div>

      <div className="p-2">
        <div className="flex gap-0.5 mb-1.5">
          {[1, 2, 3, 4, 5].map((n) => (
            <button
              key={n}
              onClick={() => rate(n)}
              className={`transition-colors ${
                rating && n <= rating ? 'text-warn' : 'text-ink-700 hover:text-ink-500'
              }`}
            >
              <StarIcon filled={!!rating && n <= rating} />
            </button>
          ))}
        </div>

        <p className="text-xs text-ink-500 truncate">{asset.filename}</p>
      </div>
    </div>
  )
}

function StarIcon({ filled }: { filled: boolean }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill={filled ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="2">
      <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2" />
    </svg>
  )
}

function VideoIcon() {
  return (
    <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-ink-600">
      <polygon points="23 7 16 12 23 17 23 7" />
      <rect x="1" y="5" width="15" height="14" rx="2" />
    </svg>
  )
}
