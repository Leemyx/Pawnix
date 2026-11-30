import { useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import type { Color, Piece, Square } from 'chess.js'
import { colorName, pieceNames } from './study'
import { usePreferences } from '../preferencesContext'

const assets = import.meta.glob<string>('../assets/pieces/*.svg', { eager: true, query: '?url', import: 'default' })
const files = 'abcdefgh'
const squares = Array.from({ length: 64 }, (_, index) => (files[index % 8] + (8 - Math.floor(index / 8))) as Square)

export function PieceImage({ piece }: { piece: Piece }) {
  return <img className="chess-piece" src={assets['../assets/pieces/' + piece.color + piece.type.toUpperCase() + '.svg']} alt="" draggable={false} />
}

export type BoardMove = { from: Square; to: Square }
type BoardArrow = BoardMove & { rank: number }
type Drag = { from: Square; pointer: number; startX: number; startY: number; moving: boolean }
type Props = {
  pieces: ReadonlyMap<Square, Piece>
  orientation: Color
  selected?: Square
  legalTargets?: ReadonlySet<Square>
  movable?: ReadonlySet<Square>
  lastMove?: BoardMove
  queuedMove?: BoardMove
  animation?: BoardMove
  checkedKing?: Square
  coordinates?: boolean
  arrows?: BoardArrow[]
  provisionalArrows?: boolean
  onSelect?: (square: Square) => void
  onMove?: (from: Square, to: Square) => void
}

export function Chessboard({
  pieces, orientation, selected, legalTargets, movable, lastMove, queuedMove, animation,
  checkedKing, coordinates, arrows = [], provisionalArrows = false, onSelect, onMove,
}: Props) {
  const { preferences } = usePreferences()
  const showCoordinates = coordinates ?? preferences.coordinates
  const board = useRef<HTMLDivElement>(null)
  const drag = useRef<Drag | null>(null)
  const suppressClick = useRef(false)
  const [ghost, setGhost] = useState<{ from: Square; x: number; y: number }>()
  const [focused, setFocused] = useState<Square>('e2')
  const order = orientation === 'w' ? squares : [...squares].reverse()

  useLayoutEffect(() => {
    if (!preferences.animations || !animation || !board.current || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
    const indexOf = (square: Square) => orientation === 'w' ? squares.indexOf(square) : 63 - squares.indexOf(square)
    const to = indexOf(animation.to)
    const from = indexOf(animation.from)
    const piece = board.current.querySelector('[data-square="' + animation.to + '"] .chess-piece')
    if (!piece) return
    const size = board.current.clientWidth / 8
    const x = (from % 8 - to % 8) * size
    const y = (Math.floor(from / 8) - Math.floor(to / 8)) * size
    const motion = piece.animate(
      [{ transform: 'translate(' + x + 'px, ' + y + 'px)' }, { transform: 'translate(0, 0)' }],
      { duration: 155, easing: 'cubic-bezier(.2,.7,.3,1)' },
    )
    return () => motion.cancel()
  }, [animation, orientation, preferences.animations])

  function navigateSquare(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    const row = Math.floor(index / 8)
    const column = index % 8
    const next = {
      ArrowUp: row > 0 ? index - 8 : index,
      ArrowDown: row < 7 ? index + 8 : index,
      ArrowLeft: column > 0 ? index - 1 : index,
      ArrowRight: column < 7 ? index + 1 : index,
    }[event.key]
    if (next === undefined) return
    event.preventDefault()
    board.current?.querySelector<HTMLElement>('[data-square="' + order[next] + '"]')?.focus()
  }

  function startPointer(event: PointerEvent<HTMLButtonElement>, square: Square, canDrag: boolean) {
    if (!event.isPrimary || event.button !== 0) return
    suppressClick.current = false
    if (!canDrag) return
    event.currentTarget.setPointerCapture(event.pointerId)
    drag.current = { from: square, pointer: event.pointerId, startX: event.clientX, startY: event.clientY, moving: false }
  }

  function movePointer(event: PointerEvent<HTMLDivElement>) {
    const current = drag.current
    if (!current || current.pointer !== event.pointerId || !board.current) return
    if (!current.moving) {
      if (Math.hypot(event.clientX - current.startX, event.clientY - current.startY) < 5) return
      current.moving = true
      if (selected !== current.from) onSelect?.(current.from)
    }
    const bounds = board.current.getBoundingClientRect()
    setGhost({ from: current.from, x: event.clientX - bounds.left, y: event.clientY - bounds.top })
  }

  function finishPointer(event: PointerEvent<HTMLDivElement>, cancelled: boolean) {
    const current = drag.current
    if (!current || current.pointer !== event.pointerId) return
    drag.current = null
    if (!current.moving || !board.current) return
    suppressClick.current = true
    setGhost(undefined)
    if (cancelled) return
    const bounds = board.current.getBoundingClientRect()
    const column = Math.floor((event.clientX - bounds.left) / bounds.width * 8)
    const row = Math.floor((event.clientY - bounds.top) / bounds.height * 8)
    if (row >= 0 && row < 8 && column >= 0 && column < 8) onMove?.(current.from, order[row * 8 + column])
  }

  const ghostPiece = ghost && pieces.get(ghost.from)
  return (
    <div className="chessboard" ref={board} role="group" aria-label={colorName(orientation) + ' facing chessboard'}
      onPointerMove={movePointer} onPointerUp={(event) => finishPointer(event, false)}
      onPointerCancel={(event) => finishPointer(event, true)} onLostPointerCapture={(event) => finishPointer(event, true)}>
      {order.map((square, index) => {
        const piece = pieces.get(square)
        const canDrag = Boolean(onMove && movable?.has(square))
        const target = legalTargets?.has(square)
        const className = [
          'board-square', (Math.floor(index / 8) + index % 8) % 2 === 0 ? 'light-square' : 'dark-square',
          selected === square && 'selected-square', target && (piece ? 'legal-capture' : 'legal-square'),
          (lastMove?.from === square || lastMove?.to === square) && 'last-square', checkedKing === square && 'checked-square',
          (queuedMove?.from === square || queuedMove?.to === square) && 'queued-square',
          canDrag && 'movable-square', ghost?.from === square && 'drag-origin',
        ].filter(Boolean).join(' ')
        const label = square + (piece ? ', ' + colorName(piece.color) + ' ' + pieceNames[piece.type] : ', empty') +
          (target ? ', legal destination' : '')
        return (
          <button
            className={className} key={square} data-square={square} type="button"
            aria-label={label} aria-pressed={selected === square} tabIndex={focused === square ? 0 : -1}
            onFocus={() => setFocused(square)} onKeyDown={(event) => navigateSquare(event, index)}
            onPointerDown={(event) => startPointer(event, square, canDrag)}
            onClick={(event) => {
              if (event.detail === 0 || !suppressClick.current) onSelect?.(square)
            }}
          >
            {piece && <PieceImage piece={piece} />}
            {showCoordinates && index % 8 === 0 && <span className="rank-label" aria-hidden="true">{square[1]}</span>}
            {showCoordinates && index >= 56 && <span className="file-label" aria-hidden="true">{square[0]}</span>}
          </button>
        )
      })}
      {arrows.length > 0 && <svg className={provisionalArrows ? 'board-arrows provisional' : 'board-arrows'} viewBox="0 0 8 8" aria-hidden="true">
        {[...arrows].reverse().map(({ from, to, rank }) => {
          const start = order.indexOf(from)
          const end = order.indexOf(to)
          const x = start % 8 + .5
          const y = Math.floor(start / 8) + .5
          const endX = end % 8 + .5
          const endY = Math.floor(end / 8) + .5
          const length = Math.hypot(endX - x, endY - y)
          const dx = (endX - x) / length
          const dy = (endY - y) / length
          const tipX = endX + dx * .24
          const tipY = endY + dy * .24
          const baseX = endX - dx * .27
          const baseY = endY - dy * .27
          return <g key={rank} className={'engine-rank rank-' + rank}>
            <line x1={x + dx * .19} y1={y + dy * .19} x2={baseX} y2={baseY} />
            <polygon points={`${tipX},${tipY} ${baseX - dy * .24},${baseY + dx * .24} ${baseX + dy * .24},${baseY - dx * .24}`} />
          </g>
        })}
      </svg>}
      {ghost && ghostPiece && <span className="chess-drag-ghost" aria-hidden="true" style={{ left: ghost.x, top: ghost.y }}>
        <PieceImage piece={ghostPiece} />
      </span>}
    </div>
  )
}
