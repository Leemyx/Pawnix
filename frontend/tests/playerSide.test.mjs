import assert from 'node:assert/strict'
import test from 'node:test'
import { playerSide } from '../src/chess/playerSide.ts'

test('detects either color from a matching player name', () => {
  const game = { white: 'Alex', black: 'Mara' }
  assert.equal(playerSide(game, ' alex '), 'w')
  assert.equal(playerSide(game, 'MARA'), 'b')
})

test('asks for manual selection on missing or ambiguous names', () => {
  assert.equal(playerSide({ white: 'Alex', black: 'Alex' }, 'Alex'), '')
  assert.equal(playerSide({ white: '?', black: 'Mara' }, '?'), '')
  assert.equal(playerSide({ white: 'Alex', black: 'Mara' }, 'Unknown'), '')
  assert.equal(playerSide(undefined, 'Alex'), '')
})
