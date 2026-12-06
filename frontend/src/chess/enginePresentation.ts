import { Chess, type Color, type Move } from 'chess.js'

export type EngineScore = { kind: string; value: number; tablebase?: boolean }
type EngineLine = { rank: number; depth: number; score: EngineScore; moves: string[] }

export function reviewEvidenceDepth(played: number, best: number, targets?: { ProbeDepth: number; VerifyDepth: number }) {
  if (!(played > 0 && best > 0)) return 'Search depth is unavailable for this review.'
  const reached = 'Reached depth ' + played + ' for the played move and ' + best + ' for the recommended move.'
  if (!targets?.ProbeDepth || !targets.VerifyDepth) return reached + ' The saved review has no depth targets.'
  const configured = ' The initial target was ' + targets.ProbeDepth + '. The deeper verification target was ' + targets.VerifyDepth + '.'
  const limited = Math.min(played, best) < targets.ProbeDepth
    ? ' One or both evaluations stopped below the initial target. Treat this assessment as provisional.' : ''
  return reached + configured + limited
}

// Style ranking can return a shortlist. Keep the other engine lines available.
export function keepEngineAlternatives<T extends EngineLine>(engineLines: T[], ranked?: T[]): T[] {
  if (!ranked?.length) return engineLines
  const preferred = new Set(ranked.map((line) => line.moves[0]))
  return [...ranked, ...engineLines.filter((line) => !preferred.has(line.moves[0]))]
    .map((line, index) => ({ ...line, rank: index + 1 }))
}

export function candidateColorRank(rank: number, bestRank?: number) {
  if (bestRank === undefined) return rank
  return rank === bestRank ? 1 : rank < bestRank ? rank + 1 : rank
}

export function presentArrows<T extends { rank: number }>(
  lines: T[], show: boolean, verified: boolean, selectedRank?: number,
) {
  return {
    arrows: show ? lines.filter((line) => selectedRank === undefined || selectedRank === line.rank) : [],
    provisional: !verified,
  }
}

export function formatScore({ kind, value, tablebase }: EngineScore, perspective: Color) {
  const score = perspective === 'w' ? value : -value
  if (tablebase) return score > 0 ? 'TB win' : 'TB loss'
  if (kind === 'draw') return 'Draw'
  if (kind === 'mate') return (score > 0 ? '+' : '−') + 'M' + Math.abs(score)
  return (score > 0 ? '+' : score < 0 ? '−' : '') + (Math.abs(score) / 100).toFixed(2)
}

export function whiteShare({ kind, value, tablebase }: EngineScore) {
  if (kind === 'mate' || tablebase) return value > 0 ? 100 : 0
  return 50 + 50 * Math.tanh(value / 400)
}

export function explainScore(score: EngineScore, perspective: Color) {
  const side = perspective === 'w' ? 'White' : 'Black'
  const opponent = perspective === 'w' ? 'Black' : 'White'
  const ahead = (score.value > 0) === (perspective === 'w')
  if (score.kind === 'draw') return 'Draw'
  if (score.tablebase) return (ahead ? side : opponent) + ' can reach a tablebase win'
  if (score.kind === 'mate') {
    return (ahead ? side : opponent) + ' has mate in ' + Math.abs(score.value)
  }
  if (score.value === 0) return 'Equal evaluation'
  return (ahead ? side : opponent) + ' leads by ' + (Math.abs(score.value) / 100).toFixed(2) + ' pawns'
}

export function describeVariation(fen: string, line: EngineLine) {
  const chess = new Chess(fen)
  const replay: Move[] = []
  const notation: string[] = []
  try {
    for (const uci of line.moves) {
      if (!/^[a-h][1-8][a-h][1-8][qrbn]?$/.test(uci)) return
      const number = chess.moveNumber()
      const move = chess.move({ from: uci.slice(0, 2), to: uci.slice(2, 4), promotion: uci[4] })
      if (move.color === 'w') notation.push(number + '.')
      else if (!replay.length) notation.push(number + '...')
      notation.push(move.san)
      replay.push(move)
    }
  } catch {
    return
  }
  const [first] = replay
  if (!first) return
  return { rank: line.rank, depth: line.depth, score: line.score, san: first.san, uci: first.lan,
    variation: notation.join(' '), from: first.from, to: first.to, replay }
}
