import { useState } from 'react'
import { Chess, type Move, type PieceSymbol, type Square } from 'chess.js'
import { MoveBoard } from './MoveBoard'
import { message, type Message } from '../localization'
import { usePreferences } from '../preferencesContext'

type LessonText = string | { message: Message }

export type PieceExercise = {
  fen: string
  target: Square
  promotion?: Move['promotion']
  instruction: LessonText
  explanation: LessonText
  resultArrow?: { from: Square; to: Square }
}

export function PieceLesson({ piece, rule, exercises }: {
  piece: PieceSymbol
  rule: LessonText
  exercises: readonly PieceExercise[]
}) {
  const [step, setStep] = useState(0)
  const [retry, setRetry] = useState<Message>()
  const [completedMove, setCompletedMove] = useState<Move>()
  const exercise = exercises[step]
  const finished = Boolean(completedMove) && step === exercises.length - 1
  const { preferences: { language } } = usePreferences()
  const copy = (text: LessonText) => typeof text === 'string' ? text : message(language, text.message)

  function tryMove(move: Move) {
    if (move.piece === piece && move.to === exercise.target &&
        (!exercise.promotion || move.promotion === exercise.promotion)) setCompletedMove(move)
    else setRetry(new Chess(move.after).isStalemate()
      ? 'exerciseStalemate' : 'exerciseRetry')
  }

  function advance() {
    setStep(finished ? 0 : step + 1)
    setRetry(undefined)
    setCompletedMove(undefined)
  }

  return <div className="analysis-grid">
    <section className="board-panel" aria-label={message(language, 'practiceBoard')}>
      <MoveBoard key={step} fen={completedMove?.after ?? exercise.fen} orientation="w"
        enabled={!completedMove} lastMove={completedMove} hint={completedMove ? exercise.resultArrow : undefined} onMove={tryMove} />
    </section>
    <section className="analysis-side board-panel" aria-label={message(language, 'exerciseInstructions')}>
      <h2>{message(language, 'exerciseStep', { current: step + 1, total: exercises.length })}</h2>
      <p>{copy(rule)}</p>
      <p>{copy(exercise.instruction)}</p>
      <p role="status">
        {completedMove
          ? message(language, finished ? 'exerciseComplete' : 'exerciseCorrect') + ' ' + copy(exercise.explanation)
          : message(language, retry ?? 'exerciseSelect')}
      </p>
      <div>
        <button className="chess-button" type="button" disabled={!completedMove} onClick={advance}>
          {message(language, finished ? 'exerciseAgain' : 'exerciseNext')}
        </button>
      </div>
    </section>
  </div>
}
