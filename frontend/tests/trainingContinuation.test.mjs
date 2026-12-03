import assert from 'node:assert/strict'
import test from 'node:test'
import { DEFAULT_POSITION } from 'chess.js'
import { trainingContinuation } from '../src/chess/parseTrainingLine.ts'
import { replaySAN } from '../src/chess/study.ts'

test('continuation practice requires a complete legal line starting with the stored solution', () => {
  const line = ['Nf3', 'd5', 'd4', 'Nf6', 'c4']
  const result = trainingContinuation(DEFAULT_POSITION, 'g1f3', line)
  assert.deepEqual(result?.map((move) => move.lan), ['g1f3', 'd7d5', 'd2d4', 'g8f6', 'c2c4'])
  assert.equal(result[1].after, result[2].before)
  assert.equal(trainingContinuation(DEFAULT_POSITION, 'e2e4', line), undefined)
  assert.equal(trainingContinuation(DEFAULT_POSITION, 'g1f3', line.slice(0, 2)), undefined)
  assert.equal(trainingContinuation(DEFAULT_POSITION, 'g1f3', [...line, 'Qa8']), undefined)
})

test('saved review lines replay even with one move and reject mismatched or illegal evidence', () => {
  assert.equal(replaySAN(DEFAULT_POSITION, 'e2e4', ['e4'])?.[0].before, DEFAULT_POSITION)
  assert.equal(replaySAN(DEFAULT_POSITION, 'e2e4', ['d4']), undefined)
  assert.equal(replaySAN(DEFAULT_POSITION, 'e2e4', ['e4', 'Qa8']), undefined)
  const fen = 'r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1'
  assert.deepEqual(replaySAN(fen, 'e8c8', ['O-O-O', 'O-O'])?.map((move) => move.lan), ['e8c8', 'e1g1'])
})
