import type { Move } from 'chess.js'
import { describeTeachingMove } from './teachingMove'

export function TeachingInstruction({ move, waiting }: { move?: Move; waiting: boolean }) {
  const cue = move ? describeTeachingMove(move) : undefined
  return <div className="teaching-instruction" role="status" aria-atomic="true">
    {cue ? <>
      <p><strong>{cue.instruction}</strong></p>
      {cue.explanation && <p>{cue.explanation}</p>}
      <p className="teaching-notation">Chess notation <code>{cue.san}</code></p>
    </> : <p>{waiting ? 'Waiting for a Stockfish-verified move…' : 'Run analysis to see a suggested move on the board.'}</p>}
  </div>
}
