import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { checkExercises, checkResult } from '../src/chess/checkExercises.ts'

test('the check lesson uses one legal escape, a stalemate, and a checkmate', () => {
  const positions = checkExercises.map(({ fen }) => new Chess(fen))
  assert.deepEqual(positions.map(checkResult), ['Check', 'Stalemate', 'Checkmate'])
  assert.deepEqual(positions[0].moves(), ['Kb8'])
  assert.deepEqual(positions.slice(1).map((position) => position.moves()), [[], []])
  assert.equal(checkResult(new Chess()), undefined)
})
