import assert from 'node:assert/strict'
import { test } from 'node:test'
import { Chess } from 'chess.js'
import { adaptiveLevel, applyOfflineMove, createOfflineMatch, flagOfflineMatch, finishOfflineMatch, pauseOfflineMatch, remaining } from '../src/chess/offlineMatch.ts'
import { exportPGN, importPGN } from '../src/chess/study.ts'

const settings = { id: 'test', color: 'b', level: 3, training: false, adaptive: false, baseMs: 60000, incrementMs: 2000 }

test('clock charges mover, awards increment, and flags the correct color', () => {
  const game = createOfflineMatch(settings, {}, 100)
  assert.equal(game.turn, 'w')
  const played = applyOfflineMove(game, new Chess().move('e4'), 3100)
  assert.equal(played.turn, 'b')
  assert.equal(remaining(played, 'w', 4100), 59000)
  assert.equal(remaining(played, 'b', 4100), 59000)
  const paused = pauseOfflineMatch(played, 4100)
  assert.equal(remaining(paused, 'b', 60000), 59000)
  assert.equal(remaining({ ...paused, startedAt: 60000 }, 'b', 61000), 58000)
  assert.equal(flagOfflineMatch(played, 63100).study.result, '1-0')
  assert.equal(flagOfflineMatch(played, 63100, false).study.result, '1/2-1/2')
})

test('untimed match ends by mate and can branch from a saved position', () => {
  let game = createOfflineMatch({ ...settings, baseMs: 0 }, {}, 0)
  const board = new Chess()
  for (const san of ['f3', 'e5', 'g4', 'Qh4#']) game = applyOfflineMove(game, board.move(san), 1_000_000)
  assert.equal(game.study.result, '0-1')
  assert.equal(game.startedAt, null)
  const replay = createOfflineMatch(settings, {}, 10, { ...game.study, moves: game.study.moves.slice(0, 2) })
  assert.equal(replay.turn, 'w')
  assert.equal(replay.study.result, '*')
  assert.equal(importPGN(exportPGN(game.study))[0].result, '0-1')
  const resigned = finishOfflineMatch(replay, '0-1', 'You resigned')
  assert.equal(importPGN(exportPGN(resigned.study))[0].result, '0-1')
})

test('adaptive opponent moves one tier per decisive result within limits', () => {
  assert.equal(adaptiveLevel(3, '0-1', 'b'), 4)
  assert.equal(adaptiveLevel(3, '0-1', 'w'), 2)
  assert.equal(adaptiveLevel(5, '1-0', 'w'), 5)
  assert.equal(adaptiveLevel(1, '1-0', 'b'), 1)
  assert.equal(adaptiveLevel(2, '1/2-1/2', 'b'), 2)
})
