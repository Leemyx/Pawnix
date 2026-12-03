import { useState } from 'react'
import { Chess, type Color, type Move } from 'chess.js'
import { Chessboard, type BoardMove } from './Chessboard'
import { Dialog } from './NotationDialog'
import { TeachingInstruction } from './TeachingInstruction'

export function ContinuationDialog({ moves, orientation, onClose, title = 'Stockfish continuation' }: {
  moves: readonly Move[]
  orientation: Color
  onClose: () => void
  title?: string
}) {
  const [step, setStep] = useState(0)
  const [animation, setAnimation] = useState<BoardMove>()
  const previous = moves[step - 1]
  const next = moves[step]
  const position = new Chess(previous?.after ?? moves[0].before)
  const boardPieces = position.board().flat().filter((piece) => piece !== null)
  const pieces = new Map(boardPieces.map((piece) => [piece.square, piece]))
  const king = position.isCheck()
    ? boardPieces.find((piece) => piece.type === 'k' && piece.color === position.turn())?.square : undefined

  return <Dialog title={title} onClose={onClose}>
    <div className="continuation-body">
      <p className="dialog-copy">Starting position and {moves.length} {moves.length === 1 ? 'move' : 'moves'} to replay.</p>
      <Chessboard pieces={pieces} orientation={orientation} lastMove={previous} checkedKing={king}
        animation={animation} teaching={next && { from: next.from, to: next.to, colorRank: 2 }} />
      <div className="coordinate-actions">
        <button className="chess-button" type="button" disabled={step === 0} onClick={() => {
          setAnimation(undefined)
          setStep(step - 1)
        }}>Previous move</button>
        <button className="chess-button" type="button" disabled={!next} onClick={() => {
          setAnimation(next)
          setStep(step + 1)
        }}>Next move</button>
        <p role="status">{step === 0 ? 'Starting position' : `Move ${step} of ${moves.length} · ${previous.san}`}</p>
      </div>
      {next ? <TeachingInstruction move={next} waiting={false} /> : <p>End of this continuation.</p>}
    </div>
  </Dialog>
}
