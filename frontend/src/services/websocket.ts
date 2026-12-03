export type WsHandler = (data: unknown) => void

export class ReconnectingWebSocket {
  private ws: WebSocket | null = null
  private url: string
  private onMessage: WsHandler
  private shouldReconnect = true
  private retries = 0

  constructor(url: string, onMessage: WsHandler) {
    this.url = url
    this.onMessage = onMessage
  }

  connect() {
    this.shouldReconnect = true
    this.open()
  }

  private open() {
    this.ws = new WebSocket(this.url)
    this.ws.onopen = () => { this.retries = 0 }
    this.ws.onmessage = (evt) => {
      try { this.onMessage(JSON.parse(evt.data)) } catch { this.onMessage(evt.data) }
    }
    this.ws.onclose = () => {
      if (!this.shouldReconnect) return
      const delay = Math.min(1000 * 2 ** this.retries, 15000)
      this.retries += 1
      setTimeout(() => this.open(), delay)
    }
  }

  send(data: unknown) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(data))
    }
  }

  close() {
    this.shouldReconnect = false
    this.ws?.close()
  }
}
