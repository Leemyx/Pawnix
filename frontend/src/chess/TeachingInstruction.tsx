import type { Move } from 'chess.js'
import { describeTeachingMove } from './teachingMove'

export function TeachingInstruction({ move, waiting, showBestArrow = false, best = false }: {
  move?: Move
  waiting: boolean
  showBestArrow?: boolean
  best?: boolean
}) {
  const cue = move ? describeTeachingMove(move) : undefined
  return <div className="teaching-instruction" role="status" aria-atomic="true">
    {cue ? <>
      <p><strong>{cue.instruction}</strong></p>
      {cue.explanation && <p>{cue.explanation}</p>}
      <div className="teaching-footer">
        <p className="teaching-notation">Chess notation <code>{cue.san}</code></p>
        {showBestArrow && <span className="best-move-key rank-1">Amber arrow · Best move</span>}
        {!showBestArrow && best && <span className="best-move-key rank-1">Best move</span>}
      </div>
    </> : <p>{waiting ? 'Waiting for a Stockfish-verified move…' : 'Run analysis to see a suggested move on the board.'}</p>}
  </div>
}
