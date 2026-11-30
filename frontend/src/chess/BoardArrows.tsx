import type { Square } from 'chess.js'
import { arrowGeometry, type BoardMove } from './arrowGeometry'

export type BoardArrow = BoardMove & { rank: number; colorRank?: number }
export type TeachingArrow = BoardMove & { colorRank?: number }

function Arrow({ order, move, alternative }: { order: readonly Square[]; move: BoardMove; alternative: boolean }) {
  const geometry = arrowGeometry(order, move)
  if (!geometry) return null
  return <g className={alternative ? 'board-arrow alternative' : 'board-arrow'} data-from={move.from} data-to={move.to}>
    <path className="board-arrow-shaft" d={geometry.shaft} />
    <polygon points={geometry.head.map((point) => point.join(',')).join(' ')} />
  </g>
}

const colorRank = (move: BoardArrow) => move.colorRank ?? move.rank
const pathKey = (move: BoardMove) => move.from + move.to

export function BoardArrows({ order, arrows, provisional, teaching }: {
  order: readonly Square[]
  arrows: BoardArrow[]
  provisional: boolean
  teaching?: TeachingArrow
}) {
  if (!arrows.length && !teaching) return null
  // Some promotions share the same path. Paint that path once, using the
  // highest-ranked move's color so the shapes cannot darken each other.
  const paths = new Map<string, BoardArrow>()
  for (const move of [...arrows].sort((a, b) => colorRank(b) - colorRank(a))) paths.set(pathKey(move), move)
  const focusedPath = teaching && paths.get(pathKey(teaching))
  if (teaching) paths.delete(pathKey(teaching))
  const teachingRank = focusedPath ? colorRank(focusedPath) : teaching?.colorRank ?? 1
  return <svg className={provisional ? 'board-arrows provisional' : 'board-arrows'} viewBox="0 0 8 8" aria-hidden="true">
    {[...paths.values()].map((move) =>
      <Arrow key={pathKey(move)} order={order} move={move} alternative={colorRank(move) > 1} />)}
    {teaching && <Arrow order={order} move={teaching} alternative={teachingRank > 1} />}
  </svg>
}
