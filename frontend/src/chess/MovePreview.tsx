import { memo, createContext, Fragment, useContext, useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import type { Color, Move } from 'chess.js'
import { PieceImage } from './PieceImage'
import { previewCells, previewMove } from './preview'
import { boardPieceNames } from './pieceLabels'
import { message } from '../localization'
import { usePreferences } from '../preferencesContext'
import './preview.css'

export const PreviewOrientation = createContext<Color | undefined>(undefined)
type Root = string | (() => Promise<string | undefined>)
type Source = { move?: Move; fen?: Root; line?: readonly string[]; index?: number; side?: Color }

function MiniBoard({ move, side, anchor }: { move: Move; side: Color; anchor: HTMLElement }) {
  const { preferences } = usePreferences()
  const cells = previewCells(move, side)
  const rect = anchor.getBoundingClientRect()
  const size = Math.min(248, innerWidth - 32, innerHeight - 76)
  if (size < 100) return null
  const width = size + 16
  const height = size + 48
  const beside = rect.top < height + 16 && rect.bottom + height + 16 > innerHeight
  const left = beside && rect.right + width + 16 <= innerWidth ? rect.right + 8
    : beside && rect.left >= width + 16 ? rect.left - width - 8
    : Math.max(8, Math.min(innerWidth - width - 8, rect.left + rect.width / 2 - width / 2))
  const top = rect.top >= height + 16 ? rect.top - height - 8 : Math.min(innerHeight - height - 8, rect.bottom + 8)
  const center = (square: string) => {
    const i = cells.findIndex(cell => cell.square === square)
    return [i % 8 + .5, Math.floor(i / 8) + .5]
  }
  const [x,y] = center(move.from)
  const [tx,ty] = center(move.to)
  const angle = Math.atan2(ty-y,tx-x) * 180 / Math.PI
  const length = Math.hypot(tx-x,ty-y) - .29
  return createPortal(<div className="san-preview" aria-hidden="true" data-board={preferences.board}
    style={{ left, top, width }}>
    <div className="san-grid">{cells.map(({ piece, square, light }) =>
      <div key={square} data-square={square} className={light ? 'light-square' : 'dark-square'}
        data-mark={square === move.from || square === move.to || undefined}>
        {piece && <PieceImage piece={piece} />}
      </div>)}
      <svg viewBox="0 0 8 8"><g transform={`translate(${x} ${y}) rotate(${angle})`} fill="#ffcb48" stroke="#52370d" strokeWidth=".025">
        <path d={`M0 -.065 H${length-.26} V-.18 L${length} 0 L${length-.26} .18 V.065 H0 Z`} />
      </g></svg>
    </div>
    <div className="san-caption"><b>{message(preferences.language, boardPieceNames[move.color][move.piece])}</b>
      <span>{move.from} {move.captured ? '×' : '→'} {move.to}{move.promotion && '=' + move.promotion.toUpperCase()}</span>
    </div>
  </div>, anchor.closest('dialog') ?? document.body)
}

export const MoveToken = memo(function MoveToken({ move, fen, line, index = 0, side, children }: Source & { children: string }) {
  const orientation = useContext(PreviewOrientation)
  const ref = useRef<HTMLSpanElement>(null)
  const [active, setActive] = useState(false)
  const [shown, setShown] = useState<{ move: Move; side: Color }>()
  const sequence = active && line ? line.join(' ') : children
  useEffect(() => {
    if (!active) return
    let live = true
    const close = () => setActive(false)
    const escape = (e: KeyboardEvent) => { if (e.key === 'Escape') close() }
    const timer = window.setTimeout(async () => {
      try {
        const root = typeof fen === 'function' ? await fen() : fen
        if (!live) return
        const result = move ?? (root ? previewMove(root, sequence.split(' '), index) : undefined)
        if (result) setShown({ move: result, side: root ? (root.split(' ')[1] === 'b' ? 'b' : 'w') : result.color })
      } catch { /* An unavailable game leaves the notation readable. */ }
    }, 110)
    window.addEventListener('scroll', close, true)
    window.addEventListener('resize', close)
    window.addEventListener('keydown', escape)
    window.addEventListener('blur', close)
    return () => {
      live = false
      clearTimeout(timer)
      setShown(undefined)
      window.removeEventListener('scroll', close, true)
      window.removeEventListener('resize', close)
      window.removeEventListener('keydown', escape)
      window.removeEventListener('blur', close)
    }
  }, [active, move, fen, sequence, index])
  if (!move && !fen) return <>{children}</>
  return <span ref={ref} className="san-token" onPointerEnter={e => { if (e.pointerType !== 'touch') setActive(true) }}
    onPointerLeave={() => setActive(false)} onPointerDown={() => setActive(false)}>
    {children}
    {active && shown && ref.current && <MiniBoard anchor={ref.current} move={shown.move} side={side ?? orientation ?? shown.side} />}
  </span>
})

export const MoveLine = memo(function MoveLine({ moves, line, fen, side, numbered }: Source & { moves?: Move[]; numbered?: boolean }) {
  return <>{(line ?? moves?.map(m => m.san) ?? []).map((san, index) => {
    const move = moves?.[index]
    const number = numbered && move && (move.color === 'w' || index === 0) ? move.before.split(' ')[5] + (move.color === 'w' ? '. ' : '... ') : ''
    return <Fragment key={index}>{index > 0 && ' '}{number}<MoveToken move={move} fen={fen} line={line} index={index} side={side}>{san}</MoveToken></Fragment>
  })}</>
})
