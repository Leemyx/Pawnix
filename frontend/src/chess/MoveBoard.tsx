import { useMemo, useState } from 'react'
import { Chess, type Color, type Move, type Square } from 'chess.js'
import { Chessboard, type BoardMove } from './Chessboard'
import { premovePromotions, premoveTargets, type Premove } from './premove'
import { pieceNames } from './study'
import { promotionNames } from './pieceLabels'
import { message } from '../localization'
import { usePreferences } from '../preferencesContext'


export function MoveBoard({ fen, orientation, enabled, lastMove, classification, classificationReview, provisionalGrade, gradeEntrance, hint, teaching, awarenessFocus, premoveColor, queuedMove, onPremove, onMove }: {
  fen: string
  orientation: Color
  enabled: boolean
  lastMove?: BoardMove
  classificationReview?: import('../../wailsjs/go/models').intelligence.Review
  provisionalGrade?: boolean
  gradeEntrance?: boolean
  classification?: string
  hint?: BoardMove
  teaching?: BoardMove
  awarenessFocus?: Square
  premoveColor?: Color
  queuedMove?: Premove
  onPremove?: (move: Premove) => void
  onMove: (move: Move) => void
}) {
  const { preferences: { language } } = usePreferences()
  const chess = useMemo(() => new Chess(fen), [fen])
  const pieces = new Map(chess.board().flat().flatMap((piece) => piece ? [[piece.square, piece] as const] : []))
  const checkedKing = chess.isCheck()
    ? [...pieces.values()].find((piece) => piece.type === 'k' && piece.color === chess.turn())?.square : undefined
  const [selected, setSelected] = useState<Square>()
  const [promotion, setPromotion] = useState<BoardMove>()
  const moves = enabled ? chess.moves({ verbose: true }) : []
  const premove = !enabled && Boolean(premoveColor && onPremove)
  const selectedPiece = selected ? pieces.get(selected) : undefined
  const targets = new Set(premove && selected && selectedPiece?.color === premoveColor && selectedPiece
    ? premoveTargets(selected, selectedPiece) : moves.filter((move) => move.from === selected).map((move) => move.to))
  const movable = new Set(premove ? [...pieces].filter(([, piece]) => piece.color === premoveColor).map(([square]) => square)
    : moves.map((move) => move.from))

  function choose(from: Square, to: Square) {
    if (premove) {
      const piece = pieces.get(from)
      if (!piece || piece.color !== premoveColor || !premoveTargets(from, piece).includes(to)) return
      if (piece.type === 'p' && to[1] === (piece.color === 'w' ? '8' : '1')) setPromotion({ from, to })
      else {
        setSelected(undefined)
        setPromotion(undefined)
        onPremove?.({ from, to })
      }
      return
    }
    const options = moves.filter((move) => move.from === from && move.to === to)
    if (!options.length) return
    if (options[0].promotion) setPromotion({ from, to })
    else {
      setSelected(undefined)
      onMove(options[0])
    }
  }

  return <>
    <Chessboard pieces={pieces} orientation={orientation} selected={enabled || premove ? selected : undefined}
      legalTargets={premove ? undefined : targets} movable={movable} lastMove={lastMove} classification={classification} classificationReview={classificationReview} provisionalGrade={provisionalGrade} gradeEntrance={gradeEntrance}
      queuedMove={queuedMove} checkedKing={checkedKing}
      arrows={hint ? [{ ...hint, rank: 1 }] : []}
      teaching={teaching} awarenessFocus={awarenessFocus}
      onMove={enabled || premove ? choose : undefined} onSelect={enabled || premove ? (square) => {
        if (selected && targets.has(square)) choose(selected, square)
        else { setPromotion(undefined); setSelected(movable.has(square) ? square : undefined) }
      } : undefined} />
    {enabled && promotion && <div className="engine-actions" aria-label={message(language, 'choosePromotion')}>
      {moves.filter((move) => move.from === promotion.from && move.to === promotion.to).map((move) =>
        <button key={move.lan} className="chess-button" onClick={() => {
          setPromotion(undefined)
          setSelected(undefined)
          onMove(move)
        }}>{move.promotion && move.promotion in promotionNames
          ? `${message(language, promotionNames[move.promotion as keyof typeof promotionNames])} (${move.san})` : move.san}</button>)}
    </div>}
    {premove && promotion && <div className="engine-actions" aria-label="Choose premove promotion">
      {premovePromotions.map((piece) => <button key={piece} type="button" className="chess-button" onClick={() => {
        onPremove?.({ ...promotion, promotion: piece })
        setPromotion(undefined)
        setSelected(undefined)
      }}>{pieceNames[piece]}</button>)}
    </div>}
  </>
}
