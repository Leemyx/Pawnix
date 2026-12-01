import assert from 'node:assert/strict'
import test from 'node:test'
import { DEFAULT_POSITION } from 'chess.js'
import { trainingContinuation } from '../src/chess/parseTrainingLine.ts'

test('continuation practice requires a complete legal line starting with the stored solution', () => {
  const line = ['Nf3', 'd5', 'd4', 'Nf6', 'c4']
  const result = trainingContinuation(DEFAULT_POSITION, 'g1f3', line)
  assert.deepEqual(result?.map((move) => move.lan), ['g1f3', 'd7d5', 'd2d4', 'g8f6', 'c2c4'])
  assert.equal(result[1].after, result[2].before)
  assert.equal(trainingContinuation(DEFAULT_POSITION, 'e2e4', line), undefined)
  assert.equal(trainingContinuation(DEFAULT_POSITION, 'g1f3', line.slice(0, 2)), undefined)
  assert.equal(trainingContinuation(DEFAULT_POSITION, 'g1f3', [...line, 'Qa8']), undefined)
})
