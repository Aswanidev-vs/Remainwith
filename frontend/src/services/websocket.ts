export type WsHandler = (data: unknown) => void
export type WsUrl = string | (() => Promise<string>)

export class ReconnectingWebSocket {
  private ws: WebSocket | null = null
  private url: WsUrl
  private onMessage: WsHandler
  private onOpen?: () => void
  private onClose?: () => void
  private shouldReconnect = false
  private retries = 0
  private openInProgress = false

  constructor(url: WsUrl, onMessage: WsHandler, onOpen?: () => void, onClose?: () => void) {
    this.url = url
    this.onMessage = onMessage
    this.onOpen = onOpen
    this.onClose = onClose
  }

  connect() {
    this.shouldReconnect = true
    void this.open()
  }

  private async resolveUrl() {
    return typeof this.url === 'function' ? await this.url() : this.url
  }

  private async open() {
    if (this.openInProgress || !this.shouldReconnect) return
    this.openInProgress = true
    try {
      const url = await this.resolveUrl()
      if (!this.shouldReconnect) return
      const ws = new WebSocket(url)
      this.ws = ws
      ws.onopen = () => { this.retries = 0; this.onOpen?.() }
      ws.onmessage = (evt) => {
        try { this.onMessage(JSON.parse(evt.data)) } catch { this.onMessage(evt.data) }
      }
      ws.onclose = () => {
        this.onClose?.()
        if (!this.shouldReconnect) return
        const delay = Math.min(1000 * 2 ** this.retries, 15000)
        this.retries += 1
        setTimeout(() => { void this.open() }, delay)
      }
    } catch {
      if (this.shouldReconnect) {
        const delay = Math.min(1000 * 2 ** this.retries, 15000)
        this.retries += 1
        setTimeout(() => { void this.open() }, delay)
      }
    } finally {
      this.openInProgress = false
    }
  }

  send(data: unknown) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(data))
    }
  }

  get isOpen() {
    return this.ws?.readyState === WebSocket.OPEN
  }

  close() {
    this.shouldReconnect = false
    this.ws?.close()
    this.ws = null
  }
}
