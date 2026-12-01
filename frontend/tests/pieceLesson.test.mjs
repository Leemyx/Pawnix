import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { rookExercises } from '../src/chess/rookExercises.ts'
import { bishopExercises } from '../src/chess/bishopExercises.ts'
import { knightExercises, queenExercises, kingExercises, pawnExercises } from '../src/chess/basicPieceExercises.ts'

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

test('bishop lessons use legal diagonal moves and stop at occupied squares', () => {
  for (const [index, exercise] of bishopExercises.entries()) {
    const chess = new Chess(exercise.fen)
    assert.equal(chess.isCheck(), false)
    assert.equal(new Chess(exercise.fen.replace(' w ', ' b ')).isCheck(), false)
    assert.equal(new Chess(exercise.fen.replace(' w ', ' b ')).isCheck(), false)
    const moves = chess.moves({ square: 'd4', verbose: true })
    const solution = moves.find((move) => move.to === exercise.target)
    assert.equal(solution?.piece, 'b')
    assert.equal(solution.captured, index === 1 ? 'n' : undefined)
    assert.ok(!moves.some((move) => move.to === 'e4'))
    if (solution.captured) assert.ok(!moves.some((move) => ['c3', 'b2', 'g7'].includes(move.to)))
  }
})

for (const [piece, exercises, origins, captures, forbidden] of [
  ['n', knightExercises, ['d4', 'd4'], [undefined, 'b'], ['f4', 'd6']],
  ['q', queenExercises, ['d4', 'd4'], [undefined, 'n'], ['f5', 'g7']],
  ['k', kingExercises, ['a1', 'a1'], [undefined, undefined], ['a3', 'b2']],
  ['p', pawnExercises, ['d2', 'd4'], [undefined, 'n'], ['e3', 'd5']],
]) {
  test(`piece lesson for ${piece} verifies goals and rejects forbidden moves`, () => {
    assert.equal(exercises.length, origins.length)
    for (const [index, exercise] of exercises.entries()) {
      const chess = new Chess(exercise.fen)
      assert.equal(chess.isGameOver(), false)
      assert.equal(chess.isCheck(), false)
      assert.equal(new Chess(exercise.fen.replace(' w ', ' b ')).isCheck(), false)
      const moves = chess.moves({ square: origins[index], verbose: true })
      assert.ok(!moves.some((move) => move.to === forbidden[index]))
      const solution = chess.move({ from: origins[index], to: exercise.target })
      assert.equal(solution.piece, piece)
      assert.equal(solution.captured, captures[index])
    }
  })
}
