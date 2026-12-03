-- 1:1 video call rooms and WebRTC signaling.
-- Signaling is stored in D1 and polled by participants; media is peer-to-peer.

CREATE TABLE IF NOT EXISTS call_rooms (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  host_id INTEGER NOT NULL,
  guest_id INTEGER,
  status TEXT NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting','active','ended')),
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  FOREIGN KEY (host_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY (guest_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_call_rooms_code ON call_rooms(code);
CREATE INDEX IF NOT EXISTS idx_call_rooms_host ON call_rooms(host_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_call_rooms_guest ON call_rooms(guest_id, created_at DESC);

CREATE TABLE IF NOT EXISTS call_signals (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  room_id INTEGER NOT NULL,
  sender_id INTEGER NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('offer','answer','ice')),
  payload TEXT NOT NULL,
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  FOREIGN KEY (room_id) REFERENCES call_rooms(id) ON DELETE CASCADE,
  FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_call_signals_room_id ON call_signals(room_id, id);
