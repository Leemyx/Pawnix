import { usePreferences } from '../preferencesContext'
import { message, type Language, type Message } from '../localization'
import { useCallback, useEffect, useRef, useState } from 'react'
import { LoaderCircle } from 'lucide-react'
import { CancelGameHistory, ImportGameHistory, LinkChessAccount, LinkedChessAccounts, SyncChessAccounts, UnlinkChessAccount } from '../../wailsjs/go/main/App'
import type { integrations, storage } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { errorMessage } from './study'

const platforms = { chesscom: 'Chess.com', lichess: 'Lichess' } as const
type Platform = keyof typeof platforms
type SyncState = ReturnType<typeof useLinkedGameSync>

export function useLinkedGameSync(auto: string | undefined) {
  const [accounts, setAccounts] = useState<storage.LinkedChessAccount[]>([])
  const [revision, setRevision] = useState(0)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState<string>()
  const [history, setHistory] = useState<integrations.HistoryResult>()
  const [historyPlatform, setHistoryPlatform] = useState<Platform>()
  const request = useRef(0)
  const busy = useRef(false)
  const refresh = useCallback(async () => {
    const sequence = ++request.current
    const records = await LinkedChessAccounts()
    if (sequence === request.current) setAccounts(records)
    return records
  }, [])

  useEffect(() => {
    const cancel = EventsOn('chess:games-sync', (result: integrations.SyncResult) => {
      if (result.importedCount) {
        const name = platforms[result.platform as Platform]
        setNotice(`${result.importedCount} new ${result.importedCount === 1 ? 'game' : 'games'} imported from ${name}.`)
        setRevision(value => value + 1)
      }
      void refresh().catch(cause => setError(errorMessage(cause)))
    })
    return () => { cancel(); request.current++ }
  }, [refresh])

  useEffect(() => {
    let current = true
    void (async () => {
      const linked = await refresh()
      if (current && auto && linked.length) await SyncChessAccounts()
    })().catch(cause => { if (current) setError(errorMessage(cause)) })
    return () => { current = false }
  }, [auto, refresh])

  async function action(key: string, run: () => Promise<unknown>) {
    if (busy.current) return
    busy.current = true
    setPending(key)
    setError('')
    setNotice('')
    try {
      await run()
      await refresh()
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      busy.current = false
      setPending(undefined)
    }
  }

  function fullImport(platform: Platform, username: string, contact: string) {
    return action('history', async () => {
      setHistoryPlatform(platform)
      setHistory(undefined)
      let listening = true
      const off = EventsOn('chess:history-progress', (value: integrations.HistoryResult) => {
        if (listening && value.platform === platform) setHistory(value)
      })
      try {
        const result = await ImportGameHistory(platform, username, contact)
        setHistory(result)
      } finally {
        listening = false
        off()
        setHistoryPlatform(undefined)
        setRevision(value => value + 1)
      }
    })
  }

  return {
    accounts, revision, notice, error, pending, history, historyPlatform, fullImport,
    cancelHistory: () => void CancelGameHistory().catch(cause => setError(errorMessage(cause))),
    syncing: accounts.some(account => account.status === 'syncing') || pending === 'sync',
    sync: (language: Language) => action('sync', async () => {
      const results = await SyncChessAccounts()
      setNotice(results.map(row => platforms[row.platform as Platform] + ' · ' +
        (row.error || (row.cooldown ? message(language, 'historyCooldown') : '+' + row.importedCount))).join('  |  ') || message(language, 'historyBusy'))
      setRevision(value => value + 1)
    }),
    connect: (platform: Platform, username: string) => action(platform, () => LinkChessAccount(platform, username)),
    disconnect: (platform: Platform) => action(platform, () => UnlinkChessAccount(platform)),
  }
}

function RelativeSyncTime({ value, now }: { value: number; now: number }) {
  const { preferences: { language } } = usePreferences()
  if (!value) return <>{message(language, 'historyNever')}</>
  const minutes = Math.max(0, Math.floor((now - value) / 60000))
  return <time dateTime={new Date(value).toISOString()} title={new Date(value).toLocaleString()}>
    {message(language, 'historyLast')} · {new Intl.RelativeTimeFormat(language, { numeric: 'auto' }).format(-Math.max(0, minutes), 'minute')}
  </time>
}

export function GameSyncPanel({ state, settings = false }: { state: SyncState; settings?: boolean }) {
  const { preferences: { language } } = usePreferences()
  const [draft, setDraft] = useState({ chesscom: '', lichess: '' })
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    if (!state.accounts.length) return
    setNow(Date.now())
    const timer = window.setInterval(() => setNow(Date.now()), 30_000)
    return () => window.clearInterval(timer)
  }, [state.accounts.length])
  return <section className="panel engine-panel game-sync" aria-label="Game sync">
    <div className="library-tools">
      <h2>{message(language, 'historySyncTitle')}</h2>
      <button className="chess-button" type="button" disabled={!state.accounts.length || state.syncing || Boolean(state.pending)} onClick={() => void state.sync(language)}>
        {state.syncing && <LoaderCircle size={16} className="game-sync-spinner" aria-hidden="true" />}
        {message(language, state.syncing ? 'historyWorking' : 'historySync')}
      </button>
    </div>
    {!state.accounts.length && !settings && <p><a href="#settings/general">{message(language, 'historyLink')}</a></p>}
    {(Object.keys(platforms) as Platform[]).map(platform => {
      const account = state.accounts.find(item => item.platform === platform)
      if (!settings && !account) return null
      return <div key={platform} className="game-sync-account">
        {settings && !account ? <form onSubmit={(event) => { event.preventDefault(); void state.connect(platform, draft[platform]) }}>
          <label>{platforms[platform]} username <input className="chess-field" required maxLength={50} autoComplete="off"
            value={draft[platform]} onChange={event => setDraft({ ...draft, [platform]: event.target.value })} /></label>
          <button className="chess-button" disabled={Boolean(state.pending) || !draft[platform].trim()}>
            {state.pending === platform ? 'Connecting…' : 'Connect'}
          </button>
        </form> : account && <>
          <div className="library-tools">
            <strong>{platforms[platform]} · {account.username}</strong>
            {settings && <button type="button" className="chess-button" disabled={Boolean(state.pending) || account.status === 'syncing'}
              onClick={() => void state.disconnect(platform)}>Disconnect</button>}
          </div>
          <small>{account.status === 'syncing' ? message(language, 'historyWorking') : <RelativeSyncTime value={account.lastSyncedAt} now={now} />}</small>
          {account.lastError && <p className="chess-message error" role="alert">{account.lastError}</p>}
        </>}
      </div>
    })}
    {settings && <small>Public games sync about every 10 minutes while Pawnix is open.</small>}
    {state.notice && <p className="chess-message success" role="status">{state.notice}</p>}
    {state.error && <p className="chess-message error" role="alert">{state.error}</p>}
  </section>
}

export function HistoryImport({ state, platform, fallback, contact }: {
  state: SyncState; platform: Platform; fallback: string; contact: string
}) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  const account = state.accounts.find(item => item.platform === platform)
  const [draft, setDraft] = useState<string>()
  const last = state.history?.platform === platform ? state.history : undefined
  const name = draft ?? account?.username ?? last?.username ?? fallback
  const report = last?.username === name.trim().toLowerCase() ? last : undefined
  const running = state.historyPlatform === platform
  return <div className="history-import">
    <form className="library-filters" onSubmit={event => {
      event.preventDefault()
      void state.fullImport(platform, name.trim(), contact)
    }}>
      <label>{platforms[platform]} <input className="chess-field" required maxLength={50}
        placeholder={t('profileName')} value={name} disabled={running}
        onChange={event => setDraft(event.target.value)} /></label>
      <button className="chess-button primary" disabled={Boolean(state.pending) || !name.trim() || account?.status === 'syncing'}>
        {running ? t('historyWorking') : t('historyFull')}
      </button>
      {running && <button className="chess-button" type="button" onClick={state.cancelHistory}>{t('labCancel')}</button>}
    </form>
    <p className="history-note">{t('historyHelp')}</p>
    {report && <p role="status">{report.username} · {t('historyAdded')} {report.added} · {t('historyKnown')} {report.known} · {t('historySkipped')} {report.skipped}</p>}
    {report?.error && <p role="alert" className="chess-message error">{report.error}</p>}
    {!running && !report?.error && report?.added === 0 && <p>{t('historyNone')}</p>}
  </div>
}
