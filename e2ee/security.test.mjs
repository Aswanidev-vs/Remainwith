// PROTOTYPE-ONLY security harness. Passing these tests does NOT claim production E2EE.
import test from 'node:test'
import assert from 'node:assert/strict'
import { generateKey, E2EEContext, SFURelay } from './prototype.mjs'

async function setupRoom() {
  const key = await generateKey()
  const alice = new E2EEContext('alice')
  const bob = new E2EEContext('bob')
  alice.addKey(1, key)
  bob.addKey(1, key)
  return { key, alice, bob }
}

test('authorized recipients can decrypt', async () => {
  const { alice, bob } = await setupRoom()
  const frame = await alice.encryptFrame('hello')
  const pt = await bob.decryptFrame(frame, 'alice')
  assert.equal(new TextDecoder().decode(pt), 'hello')
})

test('SFU relay forwards encrypted bytes and has no key access', async () => {
  const { alice, bob } = await setupRoom()
  const relay = new SFURelay()
  const frame = await alice.encryptFrame('secret')
  // relay API takes only bytes and recipients; no key parameter exists
  assert.equal(relay.forward.length, 2)
  const delivered = relay.forward(frame, [bob])
  assert.equal(delivered, 1)
  assert.ok(relay.delivered[0].bytes instanceof Uint8Array)
  // Ensure frame is not plaintext
  assert.notEqual(new TextDecoder().decode(relay.delivered[0].bytes), 'secret')
})

test('unauthorized participant cannot decrypt', async () => {
  const { alice } = await setupRoom()
  const eve = new E2EEContext('eve') // no key
  const frame = await alice.encryptFrame('secret')
  await assert.rejects(() => eve.decryptFrame(frame, 'alice'), /NO_KEY_FOR_FRAME/)
})

test('removed participant cannot decrypt future frames after key rotation', async () => {
  const { alice, bob } = await setupRoom()
  const carol = new E2EEContext('carol')
  const key1 = alice.keys.get(1)
  carol.addKey(1, key1)
  // rotate to key 2 for remaining participants only
  const key2 = await generateKey()
  alice.addKey(2, key2)
  bob.addKey(2, key2)
  alice.removeKey(1); bob.removeKey(1) // simulate rotation cleanup
  // carol still has key1 but not key2
  const frame = await alice.encryptFrame('after-rotation')
  await assert.rejects(() => carol.decryptFrame(frame, 'alice'), /NO_KEY_FOR_FRAME/)
  const pt = await bob.decryptFrame(frame, 'alice')
  assert.equal(new TextDecoder().decode(pt), 'after-rotation')
})

test('tampered frames are rejected', async () => {
  const { alice, bob } = await setupRoom()
  const frame = await alice.encryptFrame('secret')
  const tampered = new Uint8Array(frame)
  tampered[tampered.length - 1] ^= 0x01
  await assert.rejects(() => bob.decryptFrame(tampered, 'alice'), /TAMPER_OR_AUTH_FAIL/)
})

test('replayed frames are rejected', async () => {
  const { alice, bob } = await setupRoom()
  const frame = await alice.encryptFrame('once')
  const pt = await bob.decryptFrame(frame, 'alice')
  assert.equal(new TextDecoder().decode(pt), 'once')
  await assert.rejects(() => bob.decryptFrame(frame, 'alice'), /REPLAY_DETECTED/)
})

test('reconnect does not expose old group keys improperly (simulated)', async () => {
  const { alice } = await setupRoom()
  const key2 = await generateKey()
  alice.addKey(2, key2); alice.removeKey(1)
  // reconnecting client receives only current key (key2), not old key1
  const reconnected = new E2EEContext('bob-reconnect')
  reconnected.addKey(2, key2)
  const frame = await alice.encryptFrame('new-session')
  const pt = await reconnected.decryptFrame(frame, 'alice')
  assert.equal(new TextDecoder().decode(pt), 'new-session')
  assert.equal(reconnected.hasKey(1), false)
})

test('no silent unencrypted fallback', async () => {
  const alice = new E2EEContext('alice') // no key set
  await assert.rejects(() => alice.encryptFrame('plaintext'), /NO_KEY_NO_FALLBACK/)
  const bob = new E2EEContext('bob')
  await assert.rejects(() => bob.decryptFrame(new Uint8Array([1,1,0,0,0,0,0,0,0,1,0,0,0,0,0,0,0,0,0,0,0,0,1,2,3]), 'alice'), /NO_KEY_FOR_FRAME/)
})
