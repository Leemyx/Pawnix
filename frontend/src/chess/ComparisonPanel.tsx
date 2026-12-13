import { MoveToken, MoveLine } from './MovePreview'
import { useEffect, useState } from 'react'
import type { Color } from 'chess.js'
import { CompareStudyPosition, ExplainReviewedMove, ExplainReviewedMoveOffline, ExplainVerifiedMove, ExplainVerifiedMoveOffline,
  ReviewStudyMove, SaveStyleProfile, StyleProfiles } from '../../wailsjs/go/main/App'
import { type coach, intelligence } from '../../wailsjs/go/models'
import { formatScore } from './enginePresentation'
import { errorMessage } from './study'
import { useStudyTask } from './useStudyTask'
import { MoveClassification, MoveExplanationPanel, classificationName } from './MoveClassification'
import { usePreferences } from '../preferencesContext'

const styles = ['Best', 'Aggressive', 'Hyper Aggressive', 'Defensive', 'Positional', 'Tactical', 'Brilliant', 'Human-like', 'Endgame', 'Custom']
const weightFields = [
  ['aggression', 'Aggression'], ['defense', 'Defense'], ['tactical', 'Tactical complexity'],
  ['positional', 'Positional strength'], ['sacrifice', 'Sacrifice'], ['kingSafety', 'King safety'],
  ['initiative', 'Initiative'], ['human', 'Human practicality'], ['objective', 'Objective strength'],
] as const
const defaultWeights = { aggression: 10, defense: 10, tactical: 10, positional: 10, sacrifice: 5, kingSafety: 20, initiative: 10, human: 10, objective: 25 }
const questions = {
  Strength: 'How strong is the move?',
  Threats: 'What threats are supported?',
  Reply: 'How can the opponent respond?',
  Plan: 'What plan does the move support?',
  Sacrifice: 'Does a sacrifice work?',
  Practicality: 'What should I practice?',
}

type StudyResult = { comparison: intelligence.Comparison } | { review: intelligence.Review }
type CoachMode = 'offline' | 'advanced'

export function ComparisonPanel({ fen, ready, positionBusy, style, perspective, previous, cachedReview, onReviewed, onArrow, onCoach }: {
  fen: string
  ready: boolean
  positionBusy: boolean
  style: string
  perspective: Color
  previous?: { before: string; lan: string; san: string }
  cachedReview?: intelligence.Review
  onReviewed: (review: intelligence.Review) => void
  onArrow: (uci?: string) => void
  onCoach: (uci: string) => void
}) {
  const { preferences } = usePreferences()
  const [profile, setProfile] = useState<Omit<intelligence.StyleProfile, 'convertValues'>>({
    name: '', style: style === 'Automatic' ? 'Best' : style, lossBudgetCP: 60, weights: defaultWeights,
  })
  const [saved, setSaved] = useState<intelligence.StyleProfile[]>([])
  const [saveMessage, setSaveMessage] = useState('')
  const [focusedMove, setFocusedMove] = useState('')
  const [focus, setFocus] = useState('Strength')
  const [mode, setMode] = useState<CoachMode>('offline')
  const task = useStudyTask<StudyResult>()
  const explanation = useStudyTask<{ move: string; focus: string; mode: CoachMode; result: coach.Explanation }>()
  const explainMove = mode === 'offline' ? ExplainVerifiedMoveOffline : ExplainVerifiedMove
  const explainReview = mode === 'offline' ? ExplainReviewedMoveOffline : ExplainReviewedMove

  useEffect(() => {
    let current = true
    void StyleProfiles().then((list) => { if (current) setSaved(list ?? []) }).catch(() => {})
    return () => { current = false }
  }, [])

  async function save() {
    try {
      const updated = await SaveStyleProfile(new intelligence.StyleProfile(profile))
      setSaved(updated ?? [])
      setSaveMessage('Profile saved.')
    } catch (error) {
      setSaveMessage(errorMessage(error))
    }
  }

  function start(operation: (id: string) => Promise<StudyResult>) {
    explanation.cancel()
    setFocusedMove('')
    onArrow()
    void task.run(operation)
  }

  const comparison = task.result && 'comparison' in task.result ? task.result.comparison : undefined
  const freshReview = task.result && 'review' in task.result ? task.result.review : undefined
  const review = freshReview ?? cachedReview
  useEffect(() => {
    if (freshReview) onReviewed(freshReview)
  }, [freshReview, onReviewed])
  function showExplanation(move: string) {
    if (explanation.result?.move !== move || explanation.result.focus !== focus || explanation.result.mode !== mode) return null
    const result = explanation.result.result
    return <>
      <p>{result.mode}</p>
      {result.note && <p>{result.note}</p>}
      <ul>{result.facts.map((item) => <li key={item}>{item}</li>)}</ul>
    </>
  }

  return (
    <section className="panel engine-panel" aria-label="Engine comparison">
      <header className="move-heading"><h2>Engine comparison</h2></header>
      <div className="engine-form">
        <div className="engine-fields">
          <label>Comparison style
            <select value={profile.style} disabled={task.busy} onChange={(event) => setProfile({ ...profile, style: event.target.value })}>
              {styles.map((name) => <option key={name}>{name}</option>)}
            </select>
          </label>
          <label>Loss budget ({profile.lossBudgetCP} cp)
            <input type="range" min={0} max={150} value={profile.lossBudgetCP} disabled={task.busy}
              onChange={(event) => setProfile({ ...profile, lossBudgetCP: event.target.valueAsNumber })} />
          </label>
        </div>
        {saved.length > 0 && <label>Saved styles
          <select value={profile.style === 'Custom' ? profile.name : ''} onChange={(event) => {
            const choice = saved.find((item) => item.name === event.target.value)
            if (choice) setProfile(choice)
          }}>
            <option value="">Select a saved style</option>
            {saved.map((item) => <option key={item.name}>{item.name}</option>)}
          </select>
        </label>}
        {profile.style === 'Custom' && <details open>
          <summary>Custom weights</summary>
          <label>Profile name
            <input value={profile.name} maxLength={60} onChange={(event) => setProfile({ ...profile, name: event.target.value })} />
          </label>
          <div className="engine-fields">{weightFields.map(([key, label]) =>
            <label key={key}>{label} ({profile.weights[key]})
              <input type="range" min={0} max={100} value={profile.weights[key]} disabled={task.busy}
                onChange={(event) => setProfile({ ...profile, weights: { ...profile.weights, [key]: event.target.valueAsNumber } })} />
            </label>)}</div>
          <button type="button" className="chess-button" onClick={() => void save()}>Save profile</button>
          {saveMessage && <p role="status">{saveMessage}</p>}
        </details>}
      </div>
      <div className="engine-actions">
        <button type="button" className="chess-button primary" disabled={!ready || task.busy || positionBusy || !Number.isInteger(profile.lossBudgetCP)}
          onClick={() => start(async (id) => ({ comparison: await CompareStudyPosition(id, fen, new intelligence.StyleProfile(profile)) }))}>Compare engines</button>
        {previous && !freshReview && <button type="button" className="chess-button" disabled={!ready || task.busy || positionBusy}
          onClick={() => start(async (id) => ({ review: await ReviewStudyMove(id, previous.before, previous.lan) }))}>Review {previous.san}</button>}
        {task.busy && <button type="button" className="chess-button" onClick={task.cancel}>Cancel</button>}
      </div>
      {task.busy && <p className="engine-summary" role="status">Gathering and verifying candidates…</p>}
      {task.error && <p className="engine-summary" role="alert">{task.error}</p>}
      {(Boolean(comparison?.moves?.length) || review?.Played) && <div className="engine-form">
        <label>Coach mode<select value={mode} disabled={explanation.busy}
          onChange={(event) => setMode(event.target.value === 'advanced' ? 'advanced' : 'offline')}>
          <option value="offline">Offline Coach</option>
          <option value="advanced">Advanced AI Coach · LM Studio</option>
        </select></label>
        <label>Coach question<select value={focus} disabled={explanation.busy} onChange={(event) => setFocus(event.target.value)}>
          {Object.entries(questions).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
        </select></label>
      </div>}
      {comparison && <>
        <p className="engine-summary">{comparison.sources?.join(' · ')}{comparison.unavailable?.length ? ' · Unavailable: ' + comparison.unavailable.join(', ') : ''}</p>
        {!comparison.moves?.length && <p className="engine-summary">No verified moves for this style.</p>}
        {comparison.moves?.map((move) => <details className="comparison-result" key={move.uci}>
          <summary><MoveToken fen={fen}>{move.san}</MoveToken> · {formatScore(move.score, perspective)}{move.lossCP != null ? ' · ' + move.lossCP + ' cp loss' : ''}</summary>
          <p><MoveLine fen={fen} line={move.pv} /></p>
          <p>{move.sources?.length ? 'Proposed by ' + move.sources.join(', ') : 'Legal move shortlist'} · {move.confidence} · Depth {move.depth}</p>
          <dl className="comparison-scores">
            {([['Aggression', move.scores.aggression], ['Defense', move.scores.defense], ['Tactical', move.scores.tactical],
              ['Positional', move.scores.positional], ['Brilliance', move.scores.brilliance], ['Practicality', move.scores.human],
              ['Endgame', move.scores.endgame]] as const).map(([name, value]) =>
              <div key={name}><dt>{name}</dt><dd>{value}</dd></div>)}
          </dl>
          {!!move.evidence?.length && <ul>{move.evidence.map((item) => <li key={item}>{item}</li>)}</ul>}
          <button type="button" className="chess-button" disabled={!move.verified} aria-pressed={focusedMove === move.uci} onClick={() => {
            const next = focusedMove === move.uci ? '' : move.uci
            setFocusedMove(next)
            onArrow(next || undefined)
          }}>Show on board</button>
          {move.verified && <button type="button" className="chess-button" onClick={() => onCoach(move.uci)}>Open in Coach</button>}
          <button type="button" className="chess-button" disabled={explanation.busy}
            onClick={() => void explanation.run(async (id) => ({ move: move.uci, focus, mode, result: await explainMove(id, fen, move.uci, focus) }))}>Explain</button>
          {showExplanation(move.uci)}
        </details>)}
      </>}
      {explanation.busy && <button type="button" className="chess-button" onClick={explanation.cancel}>Cancel explanation</button>}
      {explanation.error && <p role="alert">{explanation.error}</p>}
      {review && <>
        <p className="engine-summary" role="status">
          {classificationName(review.Class, preferences.language)}{preferences.moveClassifications && <MoveClassification name={review.Class} review={review} />}
          {review.Played?.Brilliance ? ' · Brilliance ' + review.Played.Brilliance : ''}
          {review.Best?.SAN ? ' · Best ' + review.Best.SAN : ''}
        </p>
        {previous && freshReview && review.Played && review.Best && <button type="button" className="chess-button" disabled={explanation.busy}
          onClick={() => void explanation.run(async (id) => ({
            move: 'review', focus, mode, result: await explainReview(id, previous.before, previous.lan, focus),
          }))}>Explain {previous.san}</button>}
        <MoveExplanationPanel fen={previous?.before} review={review} showLabel={false} />
        {showExplanation('review')}
      </>}
    </section>
  )
}
