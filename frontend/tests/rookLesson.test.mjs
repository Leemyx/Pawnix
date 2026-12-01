import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { rookExercises } from '../src/chess/rookExercises.ts'

test('rook exercises have legal vertical, horizontal and capture solutions', () => {
  const expected = [['d7', undefined], ['g4', undefined], ['d6', 'n']]
  assert.equal(rookExercises.length, expected.length)
  for (const [index, exercise] of rookExercises.entries()) {
    const chess = new Chess(exercise.fen)
    assert.equal(chess.turn(), 'w')
    assert.equal(chess.isCheck(), false)
    const legal = chess.moves({ square: 'd4', verbose: true })
    const solution = legal.find((move) => move.to === exercise.target)
    assert.equal(solution?.piece, 'r')
    assert.deepEqual([solution.to, solution.captured], expected[index])
    assert.ok(!legal.some((move) => move.to === 'e5'))
    if (solution.captured) {
      assert.ok(!legal.some((move) => ['d2', 'd3', 'd7'].includes(move.to)))
      chess.move(solution)
      assert.deepEqual(chess.get('d6'), { type: 'r', color: 'w' })
    }
  }
})
