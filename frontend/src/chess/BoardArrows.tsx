import type { Square } from 'chess.js'
import { arrowGeometry, type BoardCue, type BoardMove } from './arrowGeometry'

export type BoardArrow = BoardMove & { rank: number }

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
  teaching?: BoardCue
}) {
  if (!arrows.length && !teaching) return null
  return <svg className={provisional ? 'board-arrows provisional' : 'board-arrows'} viewBox="0 0 8 8" aria-hidden="true">
    {[...arrows].reverse().map((move) =>
      <Arrow key={move.rank} order={order} move={move} className={'engine-rank rank-' + move.rank} />)}
    {teaching && <Arrow order={order} move={teaching} className="teaching-arrow" />}
  </svg>
}
