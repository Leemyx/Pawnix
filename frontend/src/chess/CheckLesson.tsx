import { useState } from 'react'
import { Chess } from 'chess.js'
import { Chessboard } from './Chessboard'
import { checkExercises, checkResult } from './checkExercises'
import { message, type Message } from '../localization'
import { usePreferences } from '../preferencesContext'

const answers = { Check: 'lessonAnswerCheck', Checkmate: 'lessonAnswerMate', Stalemate: 'lessonAnswerPat' } as const

export function CheckLesson() {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  const [step, setStep] = useState(0)
  const [answer, setAnswer] = useState<keyof typeof answers>()
  const exercise = checkExercises[step]
  const position = new Chess(exercise.fen)
  const board = position.board().flat().filter((piece) => piece !== null)
  const pieces = new Map(board.map((piece) => [piece.square, piece]))
  const king = board.find((piece) => piece.color === position.turn() && piece.type === 'k')?.square
  const solved = Boolean(answer && answer === checkResult(position))
  const escapes = solved ? new Set(position.moves({ verbose: true }).map((move) => move.to)) : undefined
  const finished = step === checkExercises.length - 1

  return <div className="analysis-grid">
    <section className="board-panel" aria-label={t('practiceBoard')}>
      <Chessboard pieces={pieces} orientation="w" selected={king} legalTargets={escapes}
        checkedKing={solved && position.isCheck() ? king : undefined} />
    </section>
    <section className="analysis-side board-panel" aria-label={t('exerciseInstructions')}>
      <h2>{message(language, 'exerciseStep', { current: step + 1, total: checkExercises.length })}</h2>
      <p>{t('lessonCheckPrompt')}</p>
      <div className="coordinate-actions" role="group" aria-label={t('lessonCheckChoices')}>
        {(Object.keys(answers) as (keyof typeof answers)[]).map((choice) => <button className="chess-button" type="button" key={choice}
          disabled={solved} aria-pressed={choice === answer} onClick={() => setAnswer(choice)}>{t(answers[choice])}</button>)}
      </div>
      <p role="status">
        {solved ? t(finished ? 'exerciseComplete' : 'exerciseCorrect') + ' ' + t(exercise.explanation)
          : t(answer ? 'lessonCheckRetry' : 'lessonCheckChoose')}
      </p>
      <div>
        <button className="chess-button" type="button" disabled={!solved} onClick={() => {
          setStep(finished ? 0 : step + 1)
          setAnswer(undefined)
        }}>{t(finished ? 'exerciseAgain' : 'exerciseNext')}</button>
      </div>
      <details>
        <summary>{t('lessonCheckDetails')}</summary>
        <p>{t('lessonCheckDefinitions')}</p>
      </details>
    </section>
  </div>
}
