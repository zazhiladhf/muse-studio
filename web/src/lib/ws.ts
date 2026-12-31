// WebSocket client dengan auto-reconnect.
//
// Kenapa reconnect exponential? VPS bisa restart, koneksi bisa drop.
// Tanpa reconnect, app mati diam-diam dan kamu nggak tahu kuota basi.

type Handler = (data: unknown) => void

export class WsClient {
  private ws: WebSocket | null = null
  private handlers: Handler[] = []
  private reconnectAttempts = 0
  private maxAttempts = 10
  private url: string

  constructor() {
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    this.url = `${proto}//${location.host}/api/ws`
  }

  connect() {
    this.ws = new WebSocket(this.url)

    this.ws.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data)
        this.handlers.forEach((h) => h(data))
      } catch {
        this.handlers.forEach((h) => h(e.data))
      }
    }

    this.ws.onopen = () => {
      this.reconnectAttempts = 0
    }

    this.ws.onclose = () => {
      this.scheduleReconnect()
    }

    this.ws.onerror = () => {
      this.ws?.close()
    }
  }

  private scheduleReconnect() {
    if (this.reconnectAttempts >= this.maxAttempts) return
    const delay = Math.min(1000 * 2 ** this.reconnectAttempts, 30000)
    this.reconnectAttempts++
    setTimeout(() => this.connect(), delay)
  }

  on(handler: Handler) {
    this.handlers.push(handler)
    return () => {
      this.handlers = this.handlers.filter((h) => h !== handler)
    }
  }

  send(data: unknown) {
    this.ws?.send(JSON.stringify(data))
  }

  close() {
    this.maxAttempts = 0
    this.ws?.close()
  }
}

// Singleton — satu koneksi per tab
let client: WsClient | null = null

export function getWs(): WsClient {
  if (!client) {
    client = new WsClient()
    client.connect()
  }
  return client
}
