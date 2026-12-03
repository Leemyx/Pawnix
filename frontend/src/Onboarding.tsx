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
import { message, type Message } from './localization'
import { usePreferences } from './preferencesContext'

const performanceProfiles = { 'Battery Saver': 'batterySaver', Balanced: 'balanced', 'Maximum Performance': 'maximumPerformance' } as const

export function Onboarding({ state, change, finish, engineStatus, engineError, acceptEngine, chessCom }: {
  state: OnboardingState
  change: (change: Partial<OnboardingState>) => void
  finish: () => void
  engineStatus?: engine.Status
  engineError: string
  acceptEngine: (status: engine.Status) => void
  chessCom: ReturnType<typeof useChessComSync>
}) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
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

  return <section className="settings-stack" aria-label={t('setup')}>
    <div className="panel engine-panel engine-form">
      <p className="engine-summary">{message(language, 'setupStep', { current: state.step + 1, total: onboardingSteps.length })}</p>
      <h2 tabIndex={-1} ref={heading}>{t(step)}</h2>
      {step === 'language' && <LanguageSelect />}
      {step === 'experience' && <label>{t('experienceQuestion')}
        <select value={state.experience} onChange={(event) => {
          const experience = experienceLevels.find((level) => level === event.target.value)
          if (experience) change({ experience })
        }}>
          {experienceLevels.map((level) => <option key={level} value={level}>{t(level)}</option>)}
        </select>
      </label>}
      {step === 'stockfish' && <p>{t('stockfishHelp')}</p>}
      {step === 'account' && <>
        <p>{t('accountHelp')}</p>
        <label>{t('account')}<input value={username} maxLength={50} aria-invalid={!usernameValid}
          onChange={(event) => setUsername(event.target.value)} /></label>
        {!usernameValid && <p role="alert">{t('invalidUsername')}</p>}
      </>}
      {step === 'import' && <>
        <p>{t('importHelp')}</p>
        <div className="engine-actions"><button className="chess-button" type="button" onClick={() => setImporting(true)}>{t('importPGN')}</button></div>
        <ChessComImport state={chessCom} />
        {notice && <p role="status">{notice}</p>}
        {importing && <NotationDialog kind="PGN" onClose={() => setImporting(false)}
          onImport={async (text) => { setNotice(importMessage((await storePGN(text)).result)) }} />}
      </>}
      {step === 'performance' && <>
        <p>{t('performanceHelp')}</p>
        <label>{t('performanceProfile')}<select value={engineStatus?.config.profile ?? ''} disabled={!engineStatus || performanceBusy}
          onChange={(event) => {
            const profile = engineStatus?.profiles.find((preset) => preset.profile === event.target.value)
            if (profile) void savePerformance(profile)
          }}>
          <option value="">{t('chooseProfile')}</option>
          {Object.entries(performanceProfiles).map(([profile, key]) => <option key={profile} value={profile}>{t(key)}</option>)}
        </select></label>
        {performanceError && <p role="alert">{performanceError}</p>}
      </>}
      {step === 'model' && <p>{t('modelHelp')}</p>}
      {step === 'lesson' && <p>{t('lessonHelp')}</p>}
    </div>
    {step === 'stockfish' && <EngineSettings status={engineStatus} error={engineError} onSave={acceptEngine} />}
    {step === 'model' && <CoachSettings />}
    {finalStep && <CoordinateTrainer />}
    <div className="engine-actions">
      {state.step > 0 && <button className="chess-button" type="button" onClick={() => change({ step: state.step - 1 })}>{t('back')}</button>}
      <button className="chess-button primary" type="button"
        disabled={performanceBusy || (step === 'account' && !usernameValid)}
        onClick={() => {
          if (step === 'account') chessCom.setSettings((previous) => ({ ...previous, username: username.trim() }))
          advance()
        }}>{t(finalStep ? 'finishSetup' : 'next')}</button>
      {!finalStep && state.step > 1 && <button className="chess-button" type="button" onClick={advance}>{t('skipStep')}</button>}
      <button className="chess-button" type="button" onClick={finish}>{t('exitSetup')}</button>
    </div>
  </section>
}
