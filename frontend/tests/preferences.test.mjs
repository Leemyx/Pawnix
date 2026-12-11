import assert from 'node:assert/strict'
import { test } from 'node:test'
import { readFileSync, readdirSync } from 'node:fs'
import { Chess } from 'chess.js'
import { parsePreferences, defaultPreferences } from '../src/preferences.ts'

test('awareness assistance defaults to level four and persists valid choices', () => {
  assert.equal(parsePreferences(null).awarenessMaximum, 4)
  assert.equal(parsePreferences('{"awarenessMaximum":6}').awarenessMaximum, 4)
  const saved = parsePreferences('{"awarenessMaximum":5,"awarenessHighlight":false}')
  assert.equal(saved.awarenessMaximum, 5)
  assert.equal(saved.awarenessHighlight, false)
})

test('classification preferences preserve independent board, history and animation controls', () => {
  assert.deepEqual(parsePreferences(JSON.stringify({
    moveClassifications: false, boardClassifications: false, historyClassifications: true, classificationAnimations: false,
  })), {
    ...defaultPreferences, classificationAnimationMode: "off", moveClassifications: false, boardClassifications: false, historyClassifications: true, classificationAnimations: false,
  })
})
test('live offline classification requires an explicit boolean opt-in', () => {
  for (const saved of [null, '{}', '{"liveClassifications":"true"}', '{"liveClassifications":false}']) {
    assert.equal(parsePreferences(saved).liveClassifications, false)
  }
  assert.equal(parsePreferences('{"liveClassifications":true}').liveClassifications, true)
})
import { premoveTargets, resolvePremove } from '../src/chess/premove.ts'

test('preferences preserve saved themes and reject invalid fields independently', () => {
  assert.deepEqual(parsePreferences(null), defaultPreferences)
  assert.deepEqual(parsePreferences('{'), defaultPreferences)
  assert.deepEqual(parsePreferences('{"workspace":"light","board":"bad","coordinates":false,"animations":21,"premove":true}'),
    { ...defaultPreferences, workspace: 'light', coordinates: false, premove: true })
})

test('piece themes default to Kaneo and survive the saved preferences round trip', () => {
  assert.equal(parsePreferences(null).pieceTheme, 'kaneo')
  assert.equal(parsePreferences('{"board":"walnut"}').pieceTheme, 'kaneo')
  assert.equal(parsePreferences('{"pieceTheme":"invalid"}').pieceTheme, 'kaneo')
  const saved = parsePreferences(JSON.stringify({ ...defaultPreferences, pieceTheme: 'chessnut', board: 'jade' }))
  assert.equal(saved.pieceTheme, 'chessnut')
  assert.equal(saved.board, 'jade')
})

test('both piece themes bundle all twelve standard pieces and Kaneo uses a shared square viewBox', () => {
  const expected = ['b', 'w'].flatMap((color) => [...'BKNPQR'].map((piece) => color + piece + '.svg'))
  for (const path of ['pieces/', 'pieces/kaneo/']) {
    const directory = new URL('../src/assets/' + path, import.meta.url)
    assert.deepEqual(readdirSync(directory).filter((name) => name.endsWith('.svg')).sort(), expected)
  }
  for (const file of expected) {
    const svg = readFileSync(new URL('../src/assets/pieces/kaneo/' + file, import.meta.url), 'utf8')
    assert.match(svg, /viewBox="0 0 50 50"/)
    assert.doesNotMatch(svg, /<script\b|<image\b|(?:href|src)="https?:/i)
  }
})

test('premove targets allow expected movement geometry without assuming occupancy', () => {
  assert.deepEqual(new Set(premoveTargets('e2', { type: 'p', color: 'w' })), new Set(['d3', 'e3', 'f3', 'e4']))
  assert.ok(premoveTargets('e8', { type: 'k', color: 'b' }).includes('g8'))
  assert.ok(!premoveTargets('e5', { type: 'k', color: 'w' }).includes('g5'))
  assert.ok(!premoveTargets('g1', { type: 'n', color: 'w' }).includes('g8'))
})

test('queued move is checked after the reply, including check and promotion', () => {
  const board = new Chess()
  board.move('e4')
  board.move('e5')
  assert.equal(resolvePremove(board.fen(), 'w', { from: 'g1', to: 'f3' })?.san, 'Nf3')
  assert.equal(resolvePremove(board.fen(), 'b', { from: 'g8', to: 'f6' }), undefined)
  const check = '4k3/8/8/8/8/8/4r3/N3K3 w - - 0 2'
  assert.equal(resolvePremove(check, 'w', { from: 'a1', to: 'b3' }), undefined)
  const promotion = '7k/P7/8/8/8/8/8/6K1 w - - 0 2'
  assert.equal(resolvePremove(promotion, 'w', { from: 'a7', to: 'a8' }), undefined)
  assert.equal(resolvePremove(promotion, 'w', { from: 'a7', to: 'a8', promotion: 'n' })?.promotion, 'n')
})
