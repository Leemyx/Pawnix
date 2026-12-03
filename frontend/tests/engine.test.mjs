import assert from 'node:assert/strict'
import { test } from 'node:test'
import { DEFAULT_POSITION } from 'chess.js'
import { candidateColorRank, describeVariation, explainScore, formatScore, keepEngineAlternatives, presentArrows, reviewEvidenceDepth, whiteShare } from '../src/chess/enginePresentation.ts'

test('saved reviews distinguish reached depth from targets and support legacy reports', () => {
  const targets = { ProbeDepth: 12, VerifyDepth: 20 }
  assert.match(reviewEvidenceDepth(8, 12, targets), /below the initial target/)
  assert.doesNotMatch(reviewEvidenceDepth(12, 12, targets), /provisional/)
  assert.match(reviewEvidenceDepth(12, 12), /no depth targets/)
  assert.match(reviewEvidenceDepth(0, 12, targets), /unavailable/)
})

test('engine candidates have immediate provisional arrows while verification is pending', () => {
  const native = [{ rank: 1, from: 'e2', to: 'e4' }, { rank: 2, from: 'd2', to: 'd4' }]
  assert.deepEqual(presentArrows(native, true, false), { arrows: native, provisional: true })
  assert.deepEqual(presentArrows(native, true, false, 2).arrows, [native[1]])
  assert.deepEqual(presentArrows(native, false, false).arrows, [])
  const verified = [{ rank: 1, from: 'd2', to: 'd4' }]
  assert.deepEqual(presentArrows(verified, true, true), { arrows: verified, provisional: false })
  assert.deepEqual(presentArrows([], true, false).arrows, [])
})

test('style shortlists preserve all Stockfish lines and reserve the primary color for the objective best', () => {
  const raw = ['e2e4', 'd2d4', 'g1f3'].map((move, i) =>
    ({ rank: i + 1, depth: 14, score: { kind: 'cp', value: 24 - i * 8 }, moves: [move] }))
  const display = keepEngineAlternatives(raw, [{ ...raw[2], rank: 1 }, { ...raw[0], rank: 2 }])
  assert.deepEqual(display.map((line) => [line.moves[0], line.rank]), [['g1f3', 1], ['e2e4', 2], ['d2d4', 3]])
  assert.deepEqual(display.map((line) => candidateColorRank(line.rank, 2)), [2, 1, 3])
  assert.equal(presentArrows(display, true, true).arrows.length, 3)
  assert.deepEqual(keepEngineAlternatives(raw.slice(0, 1)), raw.slice(0, 1))
})

test('centipawn and mate scores display either perspective and scale the bar', () => {
  const cp = { kind: 'cp', value: -120 }
  assert.equal(formatScore(cp, 'w'), '−1.20')
  assert.equal(formatScore(cp, 'b'), '+1.20')
  assert.equal(explainScore(cp, 'w'), 'Black leads by 1.20 pawns')
  assert.equal(explainScore(cp, 'b'), 'Black leads by 1.20 pawns')
  assert.ok(whiteShare(cp) < 50)
  assert.equal(whiteShare({ kind: 'cp', value: 0 }), 50)
  const mate = { kind: 'mate', value: -3 }
  assert.equal(formatScore(mate, 'w'), '−M3')
  assert.equal(formatScore(mate, 'b'), '+M3')
  assert.equal(explainScore(mate, 'b'), 'Black has mate in 3')
  assert.equal(whiteShare(mate), 0)
  assert.equal(whiteShare({ kind: 'mate', value: 1 }), 100)
})

test('UCI variations replay in SAN with move numbers, castling, en passant and promotion', () => {
  const line = (moves) => ({ rank: 1, depth: 14, score: { kind: 'cp', value: 22 }, moves })
  const opening = describeVariation(DEFAULT_POSITION, line(['e2e4', 'e7e5', 'g1f3']))
  assert.equal(opening.variation, '1. e4 e5 2. Nf3')
  assert.deepEqual(opening.replay.map((move) => move.lan), ['e2e4', 'e7e5', 'g1f3'])
  assert.equal(opening.replay[0].before, DEFAULT_POSITION)
  assert.equal(opening.replay[0].after, opening.replay[1].before)
  assert.deepEqual([opening.from, opening.to, opening.san], ['e2', 'e4', 'e4'])
  const castling = describeVariation('r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 17', line(['e8g8', 'e1c1']))
  assert.equal(castling.variation, '17... O-O 18. O-O-O')
  const ep = describeVariation('7k/8/8/3pP3/8/8/8/K7 w - d6 0 2', line(['e5d6']))
  assert.equal(ep.san, 'exd6')
  assert.equal(describeVariation('7k/P7/8/8/8/8/8/K7 w - - 0 1', line(['a7a8r'])).san, 'a8=R+')
  assert.equal(describeVariation('8/8/8/8/8/5kq1/8/7K b - - 0 1', line(['g3g2'])).san, 'Qg2#')
  assert.equal(describeVariation(DEFAULT_POSITION, line(['e2e4', 'e7e4'])), undefined)
  assert.equal(describeVariation(DEFAULT_POSITION, line(['0000'])), undefined)
})
