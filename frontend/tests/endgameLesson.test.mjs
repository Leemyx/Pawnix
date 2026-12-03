import assert from 'node:assert/strict'
import test from 'node:test'
import { Chess } from 'chess.js'
import { rookMateExercises, queenMateExercises } from '../src/chess/endgameExercises.ts'

test('each rook endgame has exactly one legal mating move', () => {
  for (const exercise of rookMateExercises) {
    const game = new Chess(exercise.fen)
    assert.equal(game.isGameOver(), false)
    const mates = game.moves({ verbose: true }).filter((move) => {
      game.move(move.lan)
      const mate = game.isCheckmate()
      game.undo()
      return mate
    })
    assert.equal(mates.length, 1)
    assert.equal(mates[0].piece, 'r')
    assert.equal(mates[0].to, exercise.target)
  }
})

test('the queen exercise has a unique mate and a legal stalemate trap', () => {
  const [exercise] = queenMateExercises
  const game = new Chess(exercise.fen)
  assert.deepEqual(game.moves().filter((san) => san.endsWith('#')), ['Qb7#'])
  game.move({ from: 'c7', to: exercise.target })
  assert.equal(game.isCheckmate(), true)
  game.undo()
  game.move('Qb6')
  assert.equal(game.isStalemate(), true)
})
