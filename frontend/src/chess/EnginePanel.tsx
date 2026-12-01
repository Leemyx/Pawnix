import type { Color } from 'chess.js'
import { Cpu } from 'lucide-react'
import type { engine } from '../../wailsjs/go/models'
import { explainScore, formatScore, whiteShare, type describeVariation, type EngineScore } from './enginePresentation'
import { type usePositionAnalysis } from './useEngine'
import { PlayingStyleSelect } from './PlayingStyleSelect'
import type { PlayingStyle } from './playingStyle'

type Variation = NonNullable<ReturnType<typeof describeVariation>> & { colorRank: number }

export function EvaluationBar({ score, orientation, perspective, toggle }: {
  score?: EngineScore
  orientation: Color
  perspective: Color
  toggle: () => void
}) {
  if (!score) return <div className="evaluation-bar" aria-hidden="true" />
  const white = whiteShare(score)
  const direction = orientation === 'w' ? 'top' : 'bottom'
  const label = (perspective === 'w' ? 'White' : 'Black') + ' perspective. ' + explainScore(score, perspective)
  return (
    <button type="button" className="evaluation-bar" onClick={toggle} aria-pressed={perspective === 'b'}
      aria-label={label + '. Switch score perspective.'} title={label + ' · Click to switch perspective'}
      style={{ background: `linear-gradient(to ${direction}, #e8e1f5 ${white}%, #272336 ${white}%)` }}>
      <span>{formatScore(score, perspective)}</span>
    </button>
  )
}

export function EnginePanel({ status, analysis, lines, perspective, playingStyle, onPlayingStyleChange, appliedStyle,
  engineName, engineChoice, engineChoices, onEngineChoice, scoreSource, verificationMessage, prediction,
  bestRank, legalMoves, selected, onSelect, arrows, onArrows, ended, error }: {
  status?: engine.Status
  analysis: ReturnType<typeof usePositionAnalysis>
  lines: Variation[]
  perspective: Color
  playingStyle: PlayingStyle
  onPlayingStyleChange: (style: PlayingStyle) => void
  appliedStyle?: string
  engineName: string
  engineChoice: string
  engineChoices: readonly string[]
  onEngineChoice: (choice: string) => void
  scoreSource: string
  verificationMessage?: string
  prediction?: string
  bestRank?: number
  legalMoves: number
  selected?: number
  onSelect: (rank: number) => void
  arrows: boolean
  onArrows: (show: boolean) => void
  ended: boolean
  error: string
}) {
  const { result, busy, automatic, start, stop, setAutomatic } = analysis
  const canStart = !ended && (status?.kind === 'ready' || status?.kind === 'error')
  let message = result?.message || error
  if (!message) {
    if (ended) message = 'No engine search for a finished position.'
    else if (result?.state === 'stopping') message = 'Stopping analysis…'
    else if (result?.state === 'stopped') message = 'Analysis stopped.'
    else if (result?.state === 'canceled') message = 'Analysis canceled.'
    else if (busy) message = 'Analyzing position…'
    else if (!status || status.kind === 'checking') message = 'Checking ' + engineName + '…'
    else if (status.kind === 'disabled') message = 'Enable ' + engineName + ' or choose another engine.'
    else if (status.kind !== 'ready') message = status.message
    else if (!result) message = 'Ready to analyze.'
  }
  const invalid = Boolean(result?.lines?.length && !lines.length)

  return (
    <section className="panel engine-panel" aria-label={engineName + ' analysis'}>
      <header className="move-heading">
        <Cpu size={17} aria-hidden="true" /><h2>{engineName}</h2>
        {status && <a href="#settings/engines" className="engine-profile" title={engineName + ' profile settings'}>{status.config.profile}</a>}
      </header>
      <label className="engine-style-control">
        Analysis engine
        <select className="chess-button" value={engineChoice} onChange={(event) => onEngineChoice(event.target.value)}>
          {engineChoices.map((choice) => <option key={choice}>{choice}</option>)}
        </select>
      </label>
      <div className="engine-actions">
        <button type="button" className="chess-button primary" disabled={!canStart || busy} onClick={start}>Start</button>
        <button type="button" className="chess-button" disabled={!busy || result?.state === 'stopping'} onClick={() => stop(false)}>Stop</button>
        <button type="button" className="chess-button" disabled={!busy} onClick={() => stop(true)}>Cancel</button>
      </div>
      <div className="engine-toggles">
        <label><input type="checkbox" checked={automatic} onChange={(event) => setAutomatic(event.target.checked)} /> Auto-analyze</label>
        <label><input type="checkbox" checked={arrows} onChange={(event) => onArrows(event.target.checked)} /> Show arrows</label>
      </div>
      <label className="engine-style-control">
        Playing style
        <PlayingStyleSelect value={playingStyle} onChange={onPlayingStyleChange} />
      </label>
      {(message || invalid) && <p className="engine-message" role="status">{invalid ? engineName + ' returned an invalid principal variation.' : message}</p>}
      {verificationMessage && <p className="engine-summary" role="status">{verificationMessage}</p>}
      {prediction && <p className="engine-summary">Maia {status?.config.rating} predicts <strong>{prediction}</strong></p>}
      {(status?.kind === 'missing' || status?.kind === 'error') &&
        <a className="engine-profile" href="#settings/engines">Configure {engineName}</a>}
      {lines.length > 0 && <>
        <p className="engine-summary">{scoreSource === 'Maia' ? 'Maia prediction' : scoreSource + ' scores · Depth ' + lines[0].depth + ' · ' + (perspective === 'w' ? 'White' : 'Black') + ' perspective'}{appliedStyle ? ' · ' + appliedStyle : ''}{result?.cached && scoreSource === engineName ? ' · Cached' : ''}</p>
        {engineName === 'Stockfish' && status?.config.profile === 'Battery Saver' &&
          <p className="engine-summary">Battery Saver analysis may miss deeper continuations.</p>}
        {engineName === 'Stockfish' && status && <p className="engine-summary">
          {lines.length} of {status.config.multiPV} configured lines
          {legalMoves < status.config.multiPV ? ' · ' + legalMoves + (legalMoves === 1 ? ' legal move' : ' legal moves') : ''}
        </p>}
        <ol className="engine-lines" aria-label="Candidate moves">
          {lines.map((line) => (
            <li key={line.rank}>
              <button type="button" className="engine-line" aria-pressed={selected === line.rank} data-best={line.rank === bestRank || undefined}
                onClick={() => onSelect(line.rank)} title={scoreSource === 'Maia' ? undefined : explainScore(line.score, perspective)}>
                <span className={'engine-rank rank-' + line.colorRank}>{line.colorRank}</span>
                <strong>{line.san}{line.rank === bestRank && <span className="best-move-label rank-1">Best</span>}</strong>
                {scoreSource !== 'Maia' && <span className="engine-score">{formatScore(line.score, perspective)}</span>}
                <span className="engine-variation">{line.variation}</span>
              </button>
            </li>
          ))}
        </ol>
      </>}
    </section>
  )
}
