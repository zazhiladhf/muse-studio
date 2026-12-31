// Service worker — network-first untuk API, cache-first untuk asset.
//
// Kenapa network-first untuk API? Kuota harus fresh. Cache basi = kamu lihat
// angka lama dan bingung kenapa akun sudah habis tapi UI bilang ready.
//
// Cache-first untuk /assets/*? Hashed filename dari Vite = aman di-cache selamanya.

const CACHE = 'muse-studio-v1'
const ASSETS = ['/manifest.json', '/icon.svg']

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(ASSETS)))
  self.skipWaiting()
})

self.addEventListener('activate', (e) => {
  e.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k)))
    )
  )
  self.clients.claim()
})

self.addEventListener('fetch', (e) => {
  const { request } = e

  // WebSocket — jangan di-cache
  if (request.url.includes('/api/ws')) return

  // API — network-first, fallback ke cache kalau offline
  if (request.url.includes('/api/')) {
    e.respondWith(
      fetch(request)
        .then((res) => {
          const clone = res.clone()
          caches.open(CACHE).then((c) => c.put(request, clone))
          return res
        })
        .catch(() => caches.match(request))
    )
    return
  }

  // Hashed assets — cache-first
  if (request.url.includes('/assets/')) {
    e.respondWith(
      caches.match(request).then((cached) => cached || fetch(request))
    )
    return
  }

  // Navigasi — network-first, fallback ke index.html (SPA)
  if (request.mode === 'navigate') {
    e.respondWith(
      fetch(request).catch(() => caches.match('/index.html'))
    )
    return
  }
})
