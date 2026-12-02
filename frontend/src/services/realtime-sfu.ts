// Phase 7 scaffold: Cloudflare Realtime SFU integration interfaces.
// NOT connected to real Cloudflare Realtime SFU in this environment.

export interface CallSession {
  callId: string
  roomId: string
  token: string
  sfuEndpoint: string
}

export interface ParticipantMediaState {
  userId: string
  audio: boolean
  video: boolean
  screen: boolean
}

export interface RealtimeSFUClient {
  connect(session: CallSession): Promise<void>
  disconnect(): Promise<void>
  setMic(enabled: boolean): Promise<void>
  setCamera(enabled: boolean): Promise<void>
  getParticipants(): ParticipantMediaState[]
}

// Placeholder implementation until Cloudflare Realtime SDK/config is available.
export class UnconfiguredRealtimeSFUClient implements RealtimeSFUClient {
  async connect(_session: CallSession): Promise<void> { throw new Error('Cloudflare Realtime SFU not configured') }
  async disconnect(): Promise<void> {}
  async setMic(_enabled: boolean): Promise<void> {}
  async setCamera(_enabled: boolean): Promise<void> {}
  getParticipants(): ParticipantMediaState[] { return [] }
}
