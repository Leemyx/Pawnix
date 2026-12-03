import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { knightDevelopmentExercises, bishopDevelopmentExercises } from '../src/chess/openingExercises.ts'

test('the kingside knight has one starting move that controls two central squares', () => {
  const [exercise] = knightDevelopmentExercises
  const game = new Chess(exercise.fen)
  const center = ['d4', 'd5', 'e4', 'e5']
  const solutions = game.moves({ square: 'g1', verbose: true }).filter((move) => {
    game.move(move.lan)
    const count = center.filter((square) => game.attackers(square, 'w').includes(move.to)).length
    game.undo()
    return count === 2
  })
  assert.deepEqual(solutions.map((move) => move.to), [exercise.target])
})

test('the developed bishop attacks the intended pawn and clears the path for castling', () => {
  const [exercise] = bishopDevelopmentExercises
  const game = new Chess()
  for (const san of ['e4', 'e5', 'Nf3', 'Nc6']) game.move(san)
  assert.equal(game.fen(), exercise.fen)
  const bishop = game.move({ from: 'f1', to: exercise.target })
  assert.equal(bishop.san, 'Bc4')
  assert.ok(game.attackers('f7', 'w').includes(bishop.to))
  assert.equal(game.get('f7')?.type, 'p')
  assert.equal(game.get('f1'), undefined)
  assert.equal(game.get('g1'), undefined)
})
