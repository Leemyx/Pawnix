import { useMemo, useState } from 'react'
import { Chess, type Color, type Move, type Square } from 'chess.js'
import { Chessboard, type BoardMove } from './Chessboard'

export function MoveBoard({ fen, orientation, enabled, lastMove, hint, onMove }: {
  fen: string
  orientation: Color
  enabled: boolean
  lastMove?: BoardMove
  hint?: BoardMove
  onMove: (move: Move) => void
}) {
  const chess = useMemo(() => new Chess(fen), [fen])
  const pieces = new Map(chess.board().flat().flatMap((piece) => piece ? [[piece.square, piece] as const] : []))
  const [selected, setSelected] = useState<Square>()
  const [promotion, setPromotion] = useState<BoardMove>()
  const moves = enabled ? chess.moves({ verbose: true }) : []
  const targets = new Set(moves.filter((move) => move.from === selected).map((move) => move.to))

  function choose(from: Square, to: Square) {
    const options = moves.filter((move) => move.from === from && move.to === to)
    if (!options.length) return
    if (options[0].promotion) setPromotion({ from, to })
    else {
      setSelected(undefined)
      onMove(options[0])
    }
  }

  return <>
    <Chessboard pieces={pieces} orientation={orientation} selected={enabled ? selected : undefined}
      legalTargets={targets} movable={new Set(moves.map((move) => move.from))} lastMove={lastMove}
      arrows={hint ? [{ ...hint, rank: 1 }] : []}
      onMove={choose} onSelect={(square) => {
        if (!enabled) return
        if (selected && targets.has(square)) choose(selected, square)
        else { setPromotion(undefined); setSelected(square) }
      }} />
    {enabled && promotion && <div className="engine-actions" aria-label="Choose promotion">
      {moves.filter((move) => move.from === promotion.from && move.to === promotion.to).map((move) =>
        <button key={move.lan} className="chess-button" onClick={() => {
          setPromotion(undefined)
          setSelected(undefined)
          onMove(move)
        }}>{move.san}</button>)}
    </div>}
  </>
}
