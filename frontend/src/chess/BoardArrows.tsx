import type { Square } from 'chess.js'
import { arrowGeometry, type BoardCue, type BoardMove } from './arrowGeometry'

export type BoardArrow = BoardMove & { rank: number; colorRank?: number }
export type TeachingArrow = BoardCue & { colorRank?: number }

function Arrow({ order, move, className }: { order: readonly Square[]; move: BoardCue; className: string }) {
  const geometry = arrowGeometry(order, move)
  if (!geometry) return null
  const { start, corner, base, head } = geometry
  return <g className={className}>
    {corner
      ? <polyline points={[start, corner, base].map((point) => point.join(',')).join(' ')} />
      : <line x1={start[0]} y1={start[1]} x2={base[0]} y2={base[1]} />}
    <polygon points={head.map((point) => point.join(',')).join(' ')} />
  </g>
}

export function BoardArrows({ order, arrows, provisional, teaching }: {
  order: readonly Square[]
  arrows: BoardArrow[]
  provisional: boolean
  teaching?: TeachingArrow
}) {
  if (!arrows.length && !teaching) return null
  const samePath = (move: BoardMove) => teaching !== undefined && move.from === teaching.from && move.to === teaching.to
  const teachingColor = arrows.find((move) => samePath(move) && (move.colorRank ?? move.rank) === 1)
    ? 1 : teaching?.colorRank
  return <svg className={provisional ? 'board-arrows provisional' : 'board-arrows'} viewBox="0 0 8 8" aria-hidden="true">
    {[...arrows].sort((a, b) => (b.colorRank ?? b.rank) - (a.colorRank ?? a.rank))
      .filter((move) => !samePath(move))
      .map((move) => <Arrow key={move.rank} order={order} move={move} className={'engine-rank rank-' + (move.colorRank ?? move.rank)} />)}
    {teaching && <Arrow order={order} move={teaching} className={
      'teaching-arrow' + (teachingColor === undefined ? '' : ' rank-' + teachingColor)
    } />}
  </svg>
}
