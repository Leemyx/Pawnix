import type { Color, Move } from 'chess.js'
import { newStudy, playMove, positionStatus, type ChessResult, type Promotion, type Study } from './study.ts'

export type OfflineMatch = {
  id: string
  study: Study
  color: Color
  training: boolean
  adaptive: boolean
  level: number
  baseMs: number
  incrementMs: number
  clocks: Record<Color, number>
  turn: Color
  startedAt: number | null
  reason?: string
}

export function createOfflineMatch(settings: Pick<OfflineMatch, 'id' | 'color' | 'training' | 'adaptive' | 'level' | 'baseMs' | 'incrementMs'>,
  headers: Study['headers'], now: number, source?: Study): OfflineMatch {
  const study = { ...(source ?? newStudy()), headers, result: '*' as const, originalPGN: undefined }
  const ply = study.moves.length
  const turn = ply ? (study.moves[ply - 1].color === 'w' ? 'b' : 'w') : study.initialFen.split(' ')[1] as Color
  return { ...settings, study, clocks: { w: settings.baseMs, b: settings.baseMs }, turn, startedAt: now }
}

export function remaining(match: OfflineMatch, side: Color, now: number) {
  return Math.max(0, match.clocks[side] - (side === match.turn && match.startedAt !== null ? Math.max(0, now - match.startedAt) : 0))
}

export function finishOfflineMatch(match: OfflineMatch, result: ChessResult, reason: string) {
  return { ...match, study: { ...match.study, result }, reason, startedAt: null }
}

export function flagOfflineMatch(match: OfflineMatch, now: number, opponentHasMaterial = true) {
  if (!match.baseMs || match.startedAt === null || remaining(match, match.turn, now) > 0) return match
  const flagged = { ...match, clocks: { ...match.clocks, [match.turn]: 0 } }
  if (!opponentHasMaterial) return finishOfflineMatch(flagged, '1/2-1/2', 'Draw on time · Opponent has a bare king')
  return finishOfflineMatch(flagged, match.turn === 'w' ? '0-1' : '1-0', match.turn === 'w' ? 'White flagged' : 'Black flagged')
}

export function pauseOfflineMatch(match: OfflineMatch, now: number) {
  if (match.startedAt === null) return match
  const clocks = match.baseMs ? { ...match.clocks, [match.turn]: remaining(match, match.turn, now) } : match.clocks
  return { ...match, clocks, startedAt: null }
}

export function applyOfflineMove(match: OfflineMatch, move: Move, now: number) {
  if (match.study.result !== '*' || match.startedAt === null || match.turn !== move.color) return match
  const study = playMove(match.study, match.study.moves.length, move.from, move.to, move.promotion as Promotion | undefined)
  const next: OfflineMatch = {
    ...match, study, turn: move.color === 'w' ? 'b' : 'w', startedAt: now,
    clocks: match.baseMs ? { ...match.clocks, [match.turn]: remaining(match, match.turn, now) + match.incrementMs } : match.clocks,
  }
  return study.result !== '*' ? finishOfflineMatch(next, study.result, positionStatus(study, study.moves.length).text) : next
}

export function adaptiveLevel(level: number, result: ChessResult, color: Color) {
  if (result === '*' || result === '1/2-1/2') return level
  const won = result === (color === 'w' ? '1-0' : '0-1')
  return Math.max(1, Math.min(5, level + (won ? 1 : -1)))
}
