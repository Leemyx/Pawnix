import { MoveToken, MoveLine } from './MovePreview'
import type { Color } from 'chess.js'
import { Cpu } from 'lucide-react'
import type { engine } from '../../wailsjs/go/models'
import { explainScore, formatScore, whiteShare, type describeVariation, type EngineScore } from './enginePresentation'
import { type usePositionAnalysis } from './useEngine'
import { PlayingStyleSelect } from './PlayingStyleSelect'
import type { PlayingStyle } from './playingStyle'
import { message, type Message } from '../localization'
import { usePreferences } from '../preferencesContext'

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
  const { preferences: { language } } = usePreferences()
  const t = (key: Message, parameters?: Record<string, string | number>) => message(language, key, parameters)
  const canStart = !ended && (status?.kind === 'ready' || status?.kind === 'error')
  let statusText = result?.message || error
  if (!statusText) {
    if (ended) statusText = t('labFinishedPosition')
    else if (result?.state === 'stopping') statusText = t('labStopping')
    else if (result?.state === 'stopped') statusText = t('labStopped')
    else if (result?.state === 'canceled') statusText = t('labCanceled')
    else if (busy) statusText = t('labAnalyzing')
    else if (!status || status.kind === 'checking') statusText = t('labCheckingEngine', { engine: engineName })
    else if (status.kind === 'disabled') statusText = t('labEnableEngine', { engine: engineName })
    else if (status.kind !== 'ready') statusText = status.message
    else if (!result) statusText = t('labReady')
  }
  const invalid = Boolean(result?.lines?.length && !lines.length)

  return (
    <section className="panel engine-panel" aria-label={t('labEngineRegion', { engine: engineName })}>
      <header className="move-heading">
        <Cpu size={17} aria-hidden="true" /><h2>{engineName}</h2>
        {status && <a href="#settings/engines" className="engine-profile" title={t('labEngineProfile', { engine: engineName })}>{status.config.profile}</a>}
      </header>
      <label className="engine-style-control">
        {t('labEngineLabel')}
        <select className="chess-button" value={engineChoice} onChange={(event) => onEngineChoice(event.target.value)}>
          {engineChoices.map((choice) => <option key={choice}>{choice}</option>)}
        </select>
      </label>
      <div className="engine-actions">
        <button type="button" className="chess-button primary" disabled={!canStart || busy} onClick={start}>{t('labStart')}</button>
        <button type="button" className="chess-button" disabled={!busy || result?.state === 'stopping'} onClick={() => stop(false)}>{t('labStop')}</button>
        <button type="button" className="chess-button" disabled={!busy} onClick={() => stop(true)}>{t('labCancel')}</button>
      </div>
      <div className="engine-toggles">
        <label><input type="checkbox" checked={automatic} onChange={(event) => setAutomatic(event.target.checked)} /> {t('labAutoAnalyze')}</label>
        <label><input type="checkbox" checked={arrows} onChange={(event) => onArrows(event.target.checked)} /> {t('labShowArrows')}</label>
      </div>
      <label className="engine-style-control">
        {t('playingStyle')}
        <PlayingStyleSelect value={playingStyle} onChange={onPlayingStyleChange} />
      </label>
      {(statusText || invalid) && <p className="engine-message" role="status">{invalid ? t('labInvalidEngineLine', { engine: engineName }) : statusText}</p>}
      {verificationMessage && <p className="engine-summary" role="status">{verificationMessage}</p>}
      {prediction && <p className="engine-summary">{status?.config.rating
        ? t('labMaiaPredicts', { rating: status.config.rating, move: prediction })
        : <>{t('labMaiaPrediction')}: {prediction}</>}</p>}
      {(status?.kind === 'missing' || status?.kind === 'error') &&
        <a className="engine-profile" href="#settings/engines">{t('labConfigureEngine', { engine: engineName })}</a>}
      {lines.length > 0 && <>
        <p className="engine-summary">{scoreSource === 'Maia' ? t('labMaiaPrediction') : t('labScores', {
          engine: scoreSource, depth: lines[0].depth, side: t(perspective === 'w' ? 'openingWhite' : 'openingBlack'),
        })}{appliedStyle ? ' · ' + appliedStyle : ''}{result?.cached && scoreSource === engineName ? ' · ' + t('labCached') : ''}</p>
        {engineName === 'Stockfish' && status?.config.profile === 'Battery Saver' &&
          <p className="engine-summary">{t('labBatteryHint')}</p>}
        {engineName === 'Stockfish' && status && <p className="engine-summary">
          {t('labConfiguredLines', { shown: lines.length, total: status.config.multiPV })}
          {legalMoves < status.config.multiPV ? ' · ' + t('labLegalCount', { count: legalMoves }) : ''}
        </p>}
        <ol className="engine-lines" aria-label={t('labCandidateMoves')}>
          {lines.map((line) => (
            <li key={line.rank}>
              <button type="button" className="engine-line" aria-pressed={selected === line.rank} data-best={line.rank === bestRank || undefined}
                onClick={() => onSelect(line.rank)} title={scoreSource === 'Maia' ? undefined : explainScore(line.score, perspective)}>
                <span className={'engine-rank rank-' + line.colorRank}>{line.colorRank}</span>
                <strong><MoveToken move={line.replay[0]}>{line.san}</MoveToken>{line.rank === bestRank && <span className="best-move-label rank-1">{t('labBestMove')}</span>}</strong>
                {scoreSource !== 'Maia' && <span className="engine-score">{formatScore(line.score, perspective)}</span>}
                <span className="engine-variation"><MoveLine moves={line.replay} numbered /></span>
              </button>
            </li>
          ))}
        </ol>
      </>}
    </section>
  )
}
