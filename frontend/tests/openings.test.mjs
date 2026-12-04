import assert from 'node:assert/strict'
import { test } from 'node:test'
import { identifyOpening, openingLines, openingPositions, openingPracticePly, openingSide, recommendOpening, repertoireDeviation, summarizeOpenings } from '../src/chess/openings.ts'
import { localizeOpening, openingTranslations } from '../src/chess/openingTranslations.ts'

const uci = (san) => openingPositions(san.split(' ')).moves.map((move) => move.lan)

test('the opening catalog has names and plans in all three interface languages', () => {
  assert.deepEqual(Object.keys(openingTranslations).sort(), openingLines.map(({ id }) => id).sort())
  for (const line of openingLines) {
    assert.equal(localizeOpening(line, 'en'), line)
    for (const language of ['ro', 'ru']) {
      const translated = localizeOpening(line, language)
      assert.ok(translated.name.trim() && translated.idea.trim(), line.id + ' ' + language)
      assert.equal(translated.id, line.id)
      assert.equal(translated.san, line.san)
      assert.equal(translated.anchor, line.anchor)
      assert.notEqual(translated.idea, line.idea)
    }
  }
})

test('all study variations are legal and deeper openings take priority', () => {
  assert.equal(new Set(openingLines.map(({ id }) => id)).size, openingLines.length)
  for (const line of openingLines) {
    assert.equal(openingPositions(line.san).moves.length, line.san.length, line.name)
    assert.equal(identifyOpening(line.san.slice(0, line.anchor))?.id, line.id, line.name)
  }
  assert.equal(identifyOpening(uci('e4 c5')).id, 'sicilian')
  assert.equal(identifyOpening(uci('e4 c5 Nf3 d6 d4 cxd4 Nxd4 Nf6 Nc3 a6')).id, 'najdorf')
  assert.equal(identifyOpening(uci('c4 e6 d4 d5')).id, 'qg')
  assert.equal(identifyOpening(uci('b3 e5 Bb2')).id, 'nimzo-larsen')
  assert.equal(identifyOpening(uci('e4 c5 Nf3 d6 d4 cxd4 Nxd4 Nf6 Nc3 g6')).id, 'dragon')
  assert.equal(identifyOpening(uci('e4 e5 Nf3 Nc6 Bc4 Bc5 b4')).id, 'evans')
})

test('opening stats read perspective and recommendations use experience and prior losses', () => {
  const game = { id: 1, side: 'b', result: '0-1', moves: uci('e4 c5') }
  const rows = summarizeOpenings([game, { ...game, id: 2, result: '1-0' }, { ...game, id: 3, result: '1/2-1/2' }], 'b')
  const sicilian = rows.get('sicilian')
  assert.deepEqual([sicilian.wins, sicilian.losses, sicilian.draws], [1, 1, 1])
  assert.equal(recommendOpening('b', 2, rows).id, 'sicilian')
  assert.equal(recommendOpening('b', 1, rows).id, 'caro')
  assert.equal(recommendOpening('b', 3, new Map()).id, 'najdorf')
  assert.equal(recommendOpening('w', 3, rows).id, 'catalan')
  assert.equal(openingSide(openingLines.find((line) => line.id === 'nimzo')), 'b')
  assert.equal(openingSide(openingLines.find((line) => line.id === 'vienna')), 'w')
})

test('practice waits for the learner and ignores departures after the opponent diverges', () => {
  const book = openingPositions('e4 e5 Nf3 Nc6 Bc4 Bc5'.split(' '))
  assert.equal(openingPracticePly(book.moves, 0, 'b'), 1)
  assert.equal(openingPracticePly(book.moves, 2, 'b'), 3)
  const game = { id: 1, side: 'w', result: '1-0', moves: uci('e4 e5 Nf3 Nc6 Bc4 Bc5 d3') }
  assert.deepEqual(Object.fromEntries(Object.entries(repertoireDeviation(game, 'italian')).filter(([key]) => key !== 'fen')),
    { ply: 6, actual: 'd3', expected: 'c3', move: 'd2d3' })
  assert.equal(repertoireDeviation({ ...game, moves: uci('e4 e5 Nf3 Nc6 Bc4 Nf6 d3') }, 'italian'), undefined)
})
