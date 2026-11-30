import assert from 'node:assert/strict'
import test from 'node:test'
import { currentRoute } from '../src/navigation.ts'

test('opens profile examples at a valid position and preserves plain game links', () => {
  globalThis.window = { location: { hash: '#analysis/42/13' } }
  assert.equal(currentRoute().gameId, 42)
  assert.equal(currentRoute().gamePly, 13)
  window.location.hash = '#analysis/42'
  assert.equal(currentRoute().gamePly, 0)
  window.location.hash = '#analysis/42/9007199254740992'
  assert.equal(currentRoute().gamePly, 0)
  window.location.hash = '#profile'
  assert.equal(currentRoute().section.id, 'profile')
  assert.equal(currentRoute().gameId, undefined)
})
