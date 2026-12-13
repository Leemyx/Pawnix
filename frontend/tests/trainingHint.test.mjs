import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'
import { Chess } from 'chess.js'
import { firstTrainingHint, retryCue, risksMovedPiece } from '../src/chess/trainingHint.ts'
import { message, catalogs } from '../src/localization.ts'
import { importPGN } from '../src/chess/study.ts'

test('Romanian practice pack imports as three complete games with the intended learning positions', () => {
  const data = readFileSync(new URL('../../tests/Antrenament-Pawnix.pgn', import.meta.url), 'utf8')
  const games = importPGN(data)
  assert.deepEqual(games.map(game => game.result), ['1/2-1/2', '0-1', '1-0'])
  assert.equal(retryCue(games[0].moves[0]), 'drillStalemate')
  assert.equal(retryCue(games[1].moves[2]), 'drillMateRisk')
  assert.equal(retryCue(games[2].moves[5]), 'drillMateRisk')
  for (const game of games) assert.ok(new Chess(game.moves.at(-1).after).isGameOver())
})

test('practice ignores losing exchanges but detects a pinned defender and en passant', () => {
  for (const [fen, played, expected] of [
    ['6k1/8/8/3q4/5N2/2PP4/8/6K1 w - - 0 1', 'd4', false],
    ['4k3/4n3/3p4/8/8/8/8/K2QR3 b - - 0 1', 'd5', true],
    ['7k/8/8/8/2p5/8/3P4/K7 w - - 0 1', 'd4', true],
    ['7k/8/8/3p4/8/3PR3/8/K7 w - - 0 1', 'Re4', true],
  ]) {
    const position = new Chess(fen)
    const move = position.move(played)
    assert.equal(risksMovedPiece(move, position.moves({ verbose: true })), expected, fen)
  }
})

test('wrong answers explain only consequences of the submitted move in every language', () => {
  const position = new Chess()
  position.move('f3')
  position.move('e5')
  const danger = retryCue(position.move('g4'))
  assert.equal(danger, 'drillMateRisk')
  assert.doesNotMatch(message('ro', danger), /h4|damă|regină/i)
  assert.match(message('ro', danger), /mat dintr-o mutare/)
  const promotion = new Chess('8/k1P5/2K5/8/8/8/8/8 w - - 0 1')
  assert.equal(retryCue(promotion.move('c8=Q')), 'drillStalemate')
  const draw = new Chess('7k/1P6/8/8/8/8/8/K7 w - - 0 1')
  assert.equal(retryCue(draw.move('b8=N')), 'drillMaterialDraw')
  assert.equal(retryCue(new Chess().move('e4')), 'drillRetry')
  for (const key of Object.keys(catalogs.en).filter(k => k.startsWith('drill'))) {
    for (const language of ['ro', 'ru']) {
      const tokens = text => [...text.matchAll(/\{(\w+)\}/g)].map(match => match[1]).sort()
      assert.ok(catalogs[language][key], key)
      assert.deepEqual(tokens(catalogs[language][key]), tokens(catalogs.en[key]), key)
    }
  }
})

test('first hints prioritize escaping check and verified legal captures after the original move', () => {
  const check = new Chess('4r2k/8/8/8/8/8/8/4K3 w - - 0 1')
  assert.match(firstTrainingHint(check.fen(), 'Kf1', check.moves({ verbose: true })[0]), /king is under attack/)

  const position = new Chess('7k/8/8/8/2p5/8/3P4/K7 w - - 0 1')
  const solution = position.moves({ verbose: true }).find((move) => move.lan === 'a1b1')
  assert.match(firstTrainingHint(position.fen(), 'd4', solution), /could capture the piece/)
  assert.doesNotMatch(firstTrainingHint(position.fen(), 'Kb1', solution), /could capture the piece/)
  assert.doesNotMatch(firstTrainingHint(position.fen(), 'unknown', solution), /could capture the piece/)
})

test('first hints can point to a tactical goal without naming the moving piece or square', () => {
  const position = new Chess('8/8/8/8/8/5kq1/8/7K b - - 0 1')
  const mate = position.moves({ verbose: true }).find((move) => move.lan === 'g3g2')
  const text = firstTrainingHint(position.fen(), '', mate)
  assert.match(text, /attacks the opposing king/)
  assert.doesNotMatch(text, /queen|g3|g2/)
})

test('the original stalemate and mate guide early hints without exposing the answer', () => {
  const promotion = new Chess('8/k1P5/2K5/8/8/8/8/8 w - - 0 1')
  const answer = promotion.moves({ verbose: true }).find(move => move.lan === 'c7c8r')
  const hint = firstTrainingHint(promotion.fen(), 'c8=Q', answer, 'ro')
  assert.match(hint, /nu mai avea mutări legale/)
  assert.doesNotMatch(hint, /c8|turn/i)
  const position = new Chess()
  position.move('f3')
  position.move('e5')
  const safe = position.moves({ verbose: true }).find(move => move.lan === 'b1c3')
  assert.equal(firstTrainingHint(position.fen(), 'g4', safe, 'ro'), message('ro', 'drillAvoidMate'))
})
