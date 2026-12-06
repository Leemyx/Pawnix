import { useCallback, useEffect, useRef, useState } from 'react'
import { LoaderCircle } from 'lucide-react'
import { LinkChessAccount, LinkedChessAccounts, SyncChessAccounts, UnlinkChessAccount } from '../../wailsjs/go/main/App'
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

  return {
    accounts, revision, notice, error, pending,
    syncing: accounts.some(account => account.status === 'syncing') || pending === 'sync',
    sync: () => action('sync', SyncChessAccounts),
    connect: (platform: Platform, username: string) => action(platform, () => LinkChessAccount(platform, username)),
    disconnect: (platform: Platform) => action(platform, () => UnlinkChessAccount(platform)),
  }
}

function RelativeSyncTime({ value, now }: { value: number; now: number }) {
  if (!value) return <>Never synced</>
  const minutes = Math.max(0, Math.floor((now - value) / 60000))
  return <time dateTime={new Date(value).toISOString()} title={new Date(value).toLocaleString()}>
    {minutes ? `Last synced ${minutes} min ago` : 'Last synced just now'}
  </time>
}

export function GameSyncPanel({ state, settings = false }: { state: SyncState; settings?: boolean }) {
  const [draft, setDraft] = useState({ chesscom: '', lichess: '' })
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 30_000)
    return () => window.clearInterval(timer)
  }, [])
  return <section className="panel engine-panel game-sync" aria-label="Game sync">
    <div className="library-tools">
      <h2>Game sync</h2>
      <button className="chess-button" type="button" disabled={!state.accounts.length || state.syncing || Boolean(state.pending)} onClick={state.sync}>
        {state.syncing && <LoaderCircle size={16} className="game-sync-spinner" aria-hidden="true" />}
        {state.syncing ? 'Syncing games…' : 'Sync Games'}
      </button>
    </div>
    {!state.accounts.length && !settings && <p><a href="#settings/general">Connect a Chess.com or Lichess account</a></p>}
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
          <small>{account.status === 'syncing' ? 'Importing finished games…' : <RelativeSyncTime value={account.lastSyncedAt} now={now} />}</small>
          {account.lastError && <p className="chess-message error" role="alert">{account.lastError}</p>}
        </>}
      </div>
    })}
    {settings && <small>Public games sync about every 10 minutes while Pawnix is open.</small>}
    {state.notice && <p className="chess-message success" role="status">{state.notice}</p>}
    {state.error && <p className="chess-message error" role="alert">{state.error}</p>}
  </section>
}
