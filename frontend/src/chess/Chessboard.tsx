import { useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import type { Color, Piece, Square } from 'chess.js'
import { message, type Message } from '../localization'
import { usePreferences } from '../preferencesContext'
import { BoardArrows, type BoardArrow, type TeachingArrow } from './BoardArrows'
import type { BoardMove } from './arrowGeometry'
import { classificationLabel, MoveClassification } from './MoveClassification'

const assets = import.meta.glob<string>('../assets/pieces/*.svg', { eager: true, query: '?url', import: 'default' })
const files = 'abcdefgh'
const squares = Array.from({ length: 64 }, (_, index) => (files[index % 8] + (8 - Math.floor(index / 8))) as Square)
const boardPieceNames = {
  w: { p: 'boardWhitePawn', n: 'boardWhiteKnight', b: 'boardWhiteBishop', r: 'boardWhiteRook', q: 'boardWhiteQueen', k: 'boardWhiteKing' },
  b: { p: 'boardBlackPawn', n: 'boardBlackKnight', b: 'boardBlackBishop', r: 'boardBlackRook', q: 'boardBlackQueen', k: 'boardBlackKing' },
} as const

export function PieceImage({ piece }: { piece: Piece }) {
  return <img className="chess-piece" src={assets['../assets/pieces/' + piece.color + piece.type.toUpperCase() + '.svg']} alt="" draggable={false} />
}

export type { BoardMove } from './arrowGeometry'
type Drag = { from: Square; pointer: number; startX: number; startY: number; moving: boolean }
type Props = {
  pieces: ReadonlyMap<Square, Piece>
  orientation: Color
  selected?: Square
  legalTargets?: ReadonlySet<Square>
  movable?: ReadonlySet<Square>
  lastMove?: BoardMove
  classification?: string
  queuedMove?: BoardMove
  animation?: BoardMove
  checkedKing?: Square
  coordinates?: boolean
  arrows?: BoardArrow[]
  provisionalArrows?: boolean
  teaching?: TeachingArrow
  showTeachingArrow?: boolean
  onSelect?: (square: Square) => void
  onMove?: (from: Square, to: Square) => void
}

export function Chessboard({
  pieces, orientation, selected, legalTargets, movable, lastMove, classification, queuedMove, animation,
  checkedKing, coordinates, arrows = [], provisionalArrows = false, teaching, showTeachingArrow = true, onSelect, onMove,
}: Props) {
  const { preferences } = usePreferences()
  const t = (key: Message) => message(preferences.language, key)
  const showCoordinates = coordinates ?? preferences.coordinates
  const keyboardHelpId = useId()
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
    const piece = board.current.querySelector('[data-piece-square="' + animation.to + '"] .chess-piece')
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
    <div className="chessboard" ref={board} role="group" aria-label={t(orientation === 'w' ? 'boardWhiteFacing' : 'boardBlackFacing')}
      aria-describedby={keyboardHelpId}
      onPointerMove={movePointer} onPointerUp={(event) => finishPointer(event, false)}
      onPointerCancel={(event) => finishPointer(event, true)} onLostPointerCapture={(event) => finishPointer(event, true)}>
      <span className="board-keyboard-help" id={keyboardHelpId}>
        {t('boardArrowKeys')}{onSelect && ' ' + t('boardSelectKey')}
      </span>
      <div className="board-squares">
      {order.map((square, index) => {
        const piece = pieces.get(square)
        const canDrag = Boolean(onMove && movable?.has(square))
        const target = legalTargets?.has(square)
        const teachingStart = teaching?.from === square
        const teachingEnd = teaching?.to === square
        const classificationText = lastMove?.to === square && classification ? classificationLabel(classification, preferences.language) : undefined
        const className = [
          'board-square', (Math.floor(index / 8) + index % 8) % 2 === 0 ? 'light-square' : 'dark-square',
          selected === square && 'selected-square', target && (piece ? 'legal-capture' : 'legal-square'),
          (lastMove?.from === square || lastMove?.to === square) && 'last-square', checkedKing === square && 'checked-square',
          (queuedMove?.from === square || queuedMove?.to === square) && 'queued-square',
          canDrag && 'movable-square',
          teachingStart && 'teaching-start', teachingEnd && 'teaching-end',
        ].filter(Boolean).join(' ')
        const label = [
          square, t(piece ? boardPieceNames[piece.color][piece.type] : 'boardEmpty'),
          target && t(piece ? 'boardCapture' : 'boardDestination'),
          checkedKing === square && t('boardInCheck'),
          lastMove?.from === square ? t('boardMoveStart') : lastMove?.to === square && t('boardMoveEnd'),
          teachingStart ? t('boardSuggestedStart') : teachingEnd && t('boardSuggestedEnd'),
          classificationText,
        ].filter(Boolean).join(', ')
        return (
          <button
            className={className} key={square} data-square={square} type="button"
            aria-label={label} title={classificationText} aria-pressed={selected === square} tabIndex={focused === square ? 0 : -1}
            onFocus={() => setFocused(square)} onKeyDown={(event) => navigateSquare(event, index)}
            onPointerDown={(event) => startPointer(event, square, canDrag)}
            onClick={(event) => {
              if (event.detail === 0 || !suppressClick.current) onSelect?.(square)
            }}
          >
            {showCoordinates && index % 8 === 0 && <span className="rank-label" aria-hidden="true">{square[1]}</span>}
            {showCoordinates && index >= 56 && <span className="file-label" aria-hidden="true">{square[0]}</span>}
          </button>
        )
      })}
      </div>
      <BoardArrows order={order} arrows={arrows} provisional={provisionalArrows} teaching={showTeachingArrow ? teaching : undefined} />
      <div className="board-pieces" aria-hidden="true">
        {order.map((square, index) => {
          const piece = pieces.get(square)
          if (!piece) return null
          return <span key={square} data-piece-square={square} className={ghost?.from === square ? 'board-piece drag-origin' : 'board-piece'}
            style={{ gridColumn: index % 8 + 1, gridRow: Math.floor(index / 8) + 1 }}>
            <PieceImage piece={piece} />
          </span>
        })}
        {lastMove && classification && <MoveClassification key={lastMove.from + lastMove.to + classification} name={classification} onBoard
          animate={preferences.animations && preferences.classificationAnimations}
          style={{ gridColumn: order.indexOf(lastMove.to) % 8 + 1, gridRow: Math.floor(order.indexOf(lastMove.to) / 8) + 1 }} />}
      </div>
      {ghost && ghostPiece && <span className="chess-drag-ghost" aria-hidden="true" style={{ left: ghost.x, top: ghost.y }}>
        <PieceImage piece={ghostPiece} />
      </span>}
    </div>
  )
}
