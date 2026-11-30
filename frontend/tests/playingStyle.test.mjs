import assert from 'node:assert/strict'
import test from 'node:test'
import { readPlayingStyle, savePlayingStyle } from '../src/chess/playingStyle.ts'

test('defaults to Automatic and persists a valid manual override', () => {
  const storage = new Map()
  Object.defineProperty(globalThis, 'localStorage', { value: {
    getItem: (key) => storage.get(key) ?? null,
    setItem: (key, value) => storage.set(key, value),
  } })
  assert.equal(readPlayingStyle(), 'Automatic')
  savePlayingStyle('Defensive')
  assert.equal(readPlayingStyle(), 'Defensive')
  storage.set('chess-nexus.playing-style', 'invalid')
  assert.equal(readPlayingStyle(), 'Automatic')
})
