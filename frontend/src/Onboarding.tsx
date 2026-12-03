import { useEffect, useRef, useState } from 'react'
import { SaveEngineConfig } from '../wailsjs/go/main/App'
import type { engine } from '../wailsjs/go/models'
import { CoachSettings } from './CoachSettings'
import { ChessComImport, type useChessComSync } from './chess/ChessComImport'
import { CoordinateTrainer } from './chess/CoordinateTrainer'
import { EngineSettings } from './chess/EngineSettings'
import { NotationDialog } from './chess/NotationDialog'
import { importMessage, storePGN } from './chess/library'
import { errorMessage } from './chess/study'
import { LanguageSelect } from './WorkspaceSettings'
import { onboardingSteps, experienceLevels, type OnboardingState } from './onboardingState'

const titles = ['Language', 'Chess experience', 'Stockfish', 'Chess.com username', 'Import a game', 'Performance', 'LM Studio', 'First lesson']
const experienceNames = ['Complete beginner', 'Beginner', 'Intermediate', 'Advanced']
const performanceProfiles = ['Battery Saver', 'Balanced', 'Maximum Performance']

export function Onboarding({ state, change, finish, engineStatus, engineError, acceptEngine, chessCom }: {
  state: OnboardingState
  change: (change: Partial<OnboardingState>) => void
  finish: () => void
  engineStatus?: engine.Status
  engineError: string
  acceptEngine: (status: engine.Status) => void
  chessCom: ReturnType<typeof useChessComSync>
}) {
  const [username, setUsername] = useState(chessCom.settings.username)
  const [importing, setImporting] = useState(false)
  const [notice, setNotice] = useState('')
  const [performanceBusy, setPerformanceBusy] = useState(false)
  const [performanceError, setPerformanceError] = useState('')
  const heading = useRef<HTMLHeadingElement>(null)
  const step = onboardingSteps[state.step]
  useEffect(() => { heading.current?.focus() }, [step])
  const usernameValid = !username.trim() || /^[\w-]{1,50}$/.test(username.trim())
  const finalStep = step === 'lesson'
  const advance = () => finalStep ? finish() : change({ step: state.step + 1 })

  async function savePerformance(profile: engine.Config) {
    setPerformanceError('')
    setPerformanceBusy(true)
    try {
      const result = await SaveEngineConfig({ ...profile, path: engineStatus?.config.path ?? '',
        tablebases: engineStatus?.config.tablebases ?? '' })
      acceptEngine(result)
    } catch (error) {
      setPerformanceError(errorMessage(error))
    } finally {
      setPerformanceBusy(false)
    }
  }

  return <section className="settings-stack" aria-label="First-time setup">
    <div className="panel engine-panel engine-form">
      <p className="engine-summary">Step {state.step + 1} of {onboardingSteps.length}</p>
      <h2 tabIndex={-1} ref={heading}>{titles[state.step]}</h2>
      {step === 'language' && <LanguageSelect />}
      {step === 'experience' && <label>How familiar are you with chess?
        <select value={state.experience} onChange={(event) => {
          const experience = experienceLevels.find((level) => level === event.target.value)
          if (experience) change({ experience })
        }}>
          {experienceLevels.map((level, index) => <option key={level} value={level}>{experienceNames[index]}</option>)}
        </select>
      </label>}
      {step === 'stockfish' && <p>Stockfish checks moves and analyzes games. If it is missing, choose the executable from your extracted Stockfish folder. Lessons work without an engine.</p>}
      {step === 'account' && <>
        <p>Save a username if you want to import completed Chess.com games later.</p>
        <label>Chess.com username<input value={username} maxLength={50} aria-invalid={!usernameValid}
          onChange={(event) => setUsername(event.target.value)} /></label>
        {!usernameValid && <p role="alert">Use letters, numbers, underscores or hyphens.</p>}
      </>}
      {step === 'import' && <>
        <p>Import a PGN file, paste a game, or sync completed Chess.com games.</p>
        <div className="engine-actions"><button className="chess-button" type="button" onClick={() => setImporting(true)}>Import PGN</button></div>
        <ChessComImport state={chessCom} />
        {notice && <p role="status">{notice}</p>}
        {importing && <NotationDialog kind="PGN" onClose={() => setImporting(false)}
          onImport={async (text) => { setNotice(importMessage((await storePGN(text)).result)) }} />}
      </>}
      {step === 'performance' && <>
        <p>Battery Saver uses a smaller search budget. Balanced is suitable for everyday analysis. Choose Maximum Performance for deeper searches when plugged in.</p>
        <label>Performance profile<select value={engineStatus?.config.profile ?? ''} disabled={!engineStatus || performanceBusy}
          onChange={(event) => {
            const profile = engineStatus?.profiles.find((preset) => preset.profile === event.target.value)
            if (profile) void savePerformance(profile)
          }}>
          <option value="">Choose a profile</option>
          {performanceProfiles.map((profile) => <option key={profile} value={profile}>{profile}</option>)}
        </select></label>
        {performanceError && <p role="alert">{performanceError}</p>}
      </>}
      {step === 'model' && <p>LM Studio can add optional explanations. The Offline Coach is available without it.</p>}
      {step === 'lesson' && <p>Find a square by following the letters and numbers around the board.</p>}
    </div>
    {step === 'stockfish' && <EngineSettings status={engineStatus} error={engineError} onSave={acceptEngine} />}
    {step === 'model' && <CoachSettings />}
    {finalStep && <CoordinateTrainer />}
    <div className="engine-actions">
      {state.step > 0 && <button className="chess-button" type="button" onClick={() => change({ step: state.step - 1 })}>Back</button>}
      <button className="chess-button primary" type="button"
        disabled={performanceBusy || (step === 'account' && !usernameValid)}
        onClick={() => {
          if (step === 'account') chessCom.setSettings((previous) => ({ ...previous, username: username.trim() }))
          advance()
        }}>{finalStep ? 'Finish setup' : 'Continue'}</button>
      {!finalStep && state.step > 1 && <button className="chess-button" type="button" onClick={advance}>Skip step</button>}
      <button className="chess-button" type="button" onClick={finish}>Exit setup</button>
    </div>
  </section>
}
