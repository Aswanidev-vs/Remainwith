// PROTOTYPE ONLY - NOT RFC 9605 SFrame, NOT MLS. No E2EE claim.
import { webcrypto } from 'node:crypto'

const crypto = webcrypto
const te = new TextEncoder()
const td = new TextDecoder()

export async function generateKey() {
  return crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, true, ['encrypt', 'decrypt'])
}

export async function exportKeyRaw(key) {
  return new Uint8Array(await crypto.subtle.exportKey('raw', key))
}

export async function importKeyRaw(raw) {
  return crypto.subtle.importKey('raw', raw, { name: 'AES-GCM' }, true, ['encrypt', 'decrypt'])
}

function u64(n) {
  const b = new Uint8Array(8)
  new DataView(b.buffer).setBigUint64(0, BigInt(n))
  return b
}

function readU64(b, off) { return Number(new DataView(b.buffer, b.byteOffset, b.byteLength).getBigUint64(off)) }

export class E2EEContext {
  constructor(participantId) {
    this.participantId = participantId
    this.keys = new Map() // keyId -> CryptoKey
    this.currentKeyId = null
    this.counter = 0
    this.seen = new Set() // replay: `${sender}:${keyId}:${counter}`
  }

  addKey(keyId, key) { this.keys.set(keyId, key); this.currentKeyId = keyId }
  removeKey(keyId) { this.keys.delete(keyId); if (this.currentKeyId === keyId) this.currentKeyId = null }
  hasKey(keyId) { return this.keys.has(keyId) }

  async encryptFrame(plaintext) {
    if (!this.currentKeyId || !this.keys.has(this.currentKeyId)) {
      throw new Error('NO_KEY_NO_FALLBACK')
    }
    const keyId = this.currentKeyId
    const counter = ++this.counter
    const nonce = crypto.getRandomValues(new Uint8Array(12))
    const header = new Uint8Array(2 + 8 + 12)
    header[0] = 1; // version
    header[1] = keyId & 0xff;
    header.set(u64(counter), 2)
    header.set(nonce, 10)
    const pt = typeof plaintext === 'string' ? te.encode(plaintext) : plaintext
    const ct = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce, additionalData: header.slice(0, 10) }, this.keys.get(keyId), pt))
    const out = new Uint8Array(header.length + ct.length)
    out.set(header, 0)
    out.set(ct, header.length)
    return out
  }

  async decryptFrame(frame, senderId = 'unknown') {
    if (!(frame instanceof Uint8Array)) frame = new Uint8Array(frame)
    if (frame.length < 22) throw new Error('BAD_FRAME')
    const version = frame[0]
    if (version !== 1) throw new Error('UNSUPPORTED_VERSION')
    const keyId = frame[1]
    const counter = readU64(frame, 2)
    const nonce = frame.slice(10, 22)
    const ct = frame.slice(22)
    const replayKey = `${senderId}:${keyId}:${counter}`
    if (this.seen.has(replayKey)) throw new Error('REPLAY_DETECTED')
    const key = this.keys.get(keyId)
    if (!key) throw new Error('NO_KEY_FOR_FRAME')
    let pt
    try {
      pt = new Uint8Array(await crypto.subtle.decrypt({ name: 'AES-GCM', iv: nonce, additionalData: frame.slice(0, 10) }, key, ct))
    } catch {
      throw new Error('TAMPER_OR_AUTH_FAIL')
    }
    this.seen.add(replayKey)
    return pt
  }
}

// Simulated SFU relay - forwards bytes only, has no keys.
export class SFURelay {
  constructor() { this.delivered = [] }
  forward(frame, recipients) {
    // relay sees only opaque bytes
    for (const r of recipients) this.delivered.push({ to: r.participantId, bytes: frame })
    return recipients.length
  }
}
