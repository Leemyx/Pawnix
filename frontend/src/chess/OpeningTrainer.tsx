import { MoveLine } from './MovePreview'
import { useEffect, useMemo, useState } from 'react'
import { Chess, DEFAULT_POSITION, type Color } from 'chess.js'
import { OpeningGames, OpeningMove, PlayerProfile, ReviewStudyMove } from '../../wailsjs/go/main/App'
import type { intelligence } from '../../wailsjs/go/models'
import { MoveBoard } from './MoveBoard'
import { openingLines, openingPositions, openingPracticePly, openingSide, recommendOpening, repertoireDeviation, summarizeOpenings, type OpeningGame } from './openings'
import { errorMessage, importPGN } from './study'
import { useStudyTask } from './useStudyTask'
import { classificationName, MoveClassification, classificationLabel } from './MoveClassification'
import { usePreferences } from '../preferencesContext'
import { message, type Message } from '../localization'
import { localizeOpening } from './openingTranslations'

const repertoireKey = 'chess-nexus.repertoire.v1'
type SavedLine = { id: string; name: string; san: string[] }
type Repertoire = { w: string[]; b: string[]; custom: SavedLine[] }

function loadRepertoire(): Repertoire {
  try {
    const value = JSON.parse(localStorage.getItem(repertoireKey) ?? 'null') as Repertoire | null
    if (value && Array.isArray(value.w) && Array.isArray(value.b) && Array.isArray(value.custom)) {
      return { w: value.w.filter((id) => typeof id === 'string'), b: value.b.filter((id) => typeof id === 'string'),
        custom: value.custom.filter((line) => {
          if (!line || typeof line.id !== 'string' || typeof line.name !== 'string' || !Array.isArray(line.san) || line.san.length < 2 || line.san.length > 24) return false
          try { openingPositions(line.san); return true } catch { return false }
        }) }
    }
  } catch {}
  return { w: [], b: [], custom: [] }
}

function OpeningBoard({ line, side }: { line: SavedLine; side: Color }) {
  const { preferences } = usePreferences()
  const { language } = preferences
  const t = (key: Message) => message(language, key)
  const { moves, positions } = useMemo(() => openingPositions(line.san), [line.san])
  const [practice, setPractice] = useState(false)
  const [ply, setPly] = useState(0)
  const [attempt, setAttempt] = useState('')
  const [revealed, setRevealed] = useState(false)
  const [book, setBook] = useState<{ ply: number; review: intelligence.Review }>()
  const last = moves[ply - 1]
  const openingReview = book?.ply === ply ? book.review : undefined
  useEffect(() => {
    if (!last || !preferences.moveClassifications) return
    let current = true
    void OpeningMove(last.before, last.lan).then((review) => {
      if (current) setBook(review ? { ply, review } : undefined)
    }).catch(() => {
      if (current) setBook(undefined)
    })
    return () => { current = false }
  }, [ply, last, preferences.moveClassifications])
  const next = moves[ply]
  const done = ply === moves.length

  function switchMode() {
    setPly(practice ? 0 : openingPracticePly(moves, 0, side))
    setAttempt('')
    setRevealed(false)
    setPractice(!practice)
  }

  return <div className="training-board-wrap">
    <MoveBoard key={ply} fen={positions[ply]} orientation={side} enabled={practice && !done}
      lastMove={last} classification={preferences.moveClassifications && preferences.boardClassifications ? openingReview?.Class : undefined}
      classificationReview={openingReview} gradeEntrance={practice} hint={practice && revealed ? next : undefined} onMove={(played) => {
        if (played.lan !== next?.lan) {
          setAttempt(played.san)
          return
        }
        setAttempt('')
        setRevealed(false)
        setPly(openingPracticePly(moves, ply + 1, side))
      }} />
    <div className="engine-actions">
      <button className="chess-button primary" onClick={switchMode}>{t(practice ? 'openingReview' : 'openingPractice')}</button>
      {practice ? <>
        <button className="chess-button" disabled={done} onClick={() => {
          setRevealed(true)
          setAttempt('')
        }}>{t('openingShow')}</button>
        <button className="chess-button" onClick={() => { setPly(openingPracticePly(moves, 0, side)); setAttempt(''); setRevealed(false) }}>{t('openingRestart')}</button>
      </> : <>
        <button className="chess-button" disabled={ply === 0} onClick={() => setPly(ply - 1)}>{t('openingPrevious')}</button>
        <button className="chess-button" disabled={done} onClick={() => setPly(ply + 1)}>{t('openingNext')}</button>
      </>}
    </div>
    <p><MoveLine moves={moves.slice(0, practice ? ply : moves.length)} side={side} numbered /></p>
    {openingReview && openingReview.opening?.name && preferences.moveClassifications &&
      <p className="engine-summary" title={classificationLabel(openingReview.Class, language, openingReview)}>
        {openingReview.opening.eco} · {openingReview.opening.name}<MoveClassification name={openingReview.Class} review={openingReview} />
      </p>}
    {practice && <p role="status">{done ? t('openingComplete') : attempt
      ? message(language, 'openingOutside', { move: attempt })
      : revealed ? message(language, 'openingRepertoireMove', { move: next.san }) : t('openingPlay')}</p>}
  </div>
}

function DepartureList({ line, games, ready }: { line: SavedLine; games: { game: OpeningGame; ply: number }[]; ready: boolean }) {
  const { preferences } = usePreferences()
  const t = (key: Message, parameters?: Record<string, string | number>) => message(preferences.language, key, parameters)
  const task = useStudyTask<{ game: number; fen: string; move: string; review: intelligence.Review }>()
  return <details>
    <summary>{t('openingDepartures', { name: line.name })}</summary>
    <p>{t('openingDepartureHelp')}</p>
    <ul>{games.map(({ game, ply }) => {
      const deviation = repertoireDeviation(game, line.id)
      const verified = deviation && task.result?.game === game.id &&
        task.result.fen === deviation.fen && task.result.move === deviation.move ? task.result.review : undefined
      const played = verified && deviation
        ? new Chess(deviation.fen).moves({ verbose: true }).find(move => move.lan === deviation.move) : undefined
      return <li key={game.id}>
        <a href={'#analysis/' + game.id + '/' + (deviation?.ply ?? ply)}>{t('openingDepartureGame', { id: game.id })}</a>
        {' · ' + (deviation ? t('openingDepartureMoves', deviation) : t('openingNoDeparture'))}
        {deviation && <button className="chess-button" disabled={task.busy || !ready} onClick={() => void task.run(async (id) =>
          ({ game: game.id, fen: deviation.fen, move: deviation.move,
            review: await ReviewStudyMove(id, deviation.fen, deviation.move) }))}>{t('openingCheck')}</button>}
        {played && verified && preferences.moveClassifications && preferences.boardClassifications &&
          <div className="training-board-wrap"><MoveBoard fen={played.after} orientation={played.color}
            enabled={false} lastMove={played} classification={verified.Class} classificationReview={verified} onMove={() => {}} /></div>}
        {verified && <p role="status">{classificationName(verified.Class, preferences.language)}
          {preferences.moveClassifications && <MoveClassification name={verified.Class} review={verified} />}
          {verified.LossCP != null ? ' · ' + t('openingLoss', { loss: verified.LossCP }) : ''}
          {verified.Best ? <> · {t('openingBestLine', { line: '' })}<MoveLine fen={deviation?.fen} line={verified.Best.Variation} /></> : ''}</p>}
      </li>
    })}</ul>
    {task.busy && <button className="chess-button" onClick={task.cancel}>{t('openingCancelCheck')}</button>}
    {task.error && <p role="alert">{task.error}</p>}
  </details>
}

export function OpeningTrainer({ defaultPlayer, ready }: { defaultPlayer: string; ready: boolean }) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  const [side, setSide] = useState<Color>('b')
  const [level, setLevel] = useState(1)
  const [selected, setSelected] = useState('caro')
  const [repertoire, setRepertoire] = useState(loadRepertoire)
  const [player, setPlayer] = useState(defaultPlayer)
  const [subject, setSubject] = useState(defaultPlayer)
  const [revision, setRevision] = useState(0)
  const [games, setGames] = useState<OpeningGame[]>()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [notation, setNotation] = useState('')
  const [name, setName] = useState('')
  const [lineError, setLineError] = useState('')
  const localizedCatalog = useMemo(() => openingLines.map((item) => localizeOpening(item, language)), [language])
  const lines = [...localizedCatalog, ...repertoire.custom]
  const line = lines.find((item) => item.id === selected) ?? lines[0]
  const stats = useMemo(() => summarizeOpenings(games ?? [], side), [games, side])
  const suggested = recommendOpening(side, level, stats)
  const saved = repertoire[side].includes(line.id)
  const selectedStats = stats.get(line.id)

  function chooseSide(next: Color) {
    setSide(next)
    const recommended = recommendOpening(next, level, summarizeOpenings(games ?? [], next))
    if (recommended) setSelected(recommended.id)
  }

  function chooseVariation(id: string) {
    setSelected(id)
    const catalogLine = openingLines.find((item) => item.id === id)
    if (catalogLine) setSide(openingSide(catalogLine))
  }

  useEffect(() => {
    if (defaultPlayer) {
      setPlayer((value) => value || defaultPlayer)
      setSubject((value) => value || defaultPlayer)
      return
    }
    let current = true
    void PlayerProfile().then((profile) => {
      if (current && profile?.player) {
        setPlayer((value) => value || profile.player)
        setSubject((value) => value || profile.player)
      }
    }).catch(() => {})
    return () => { current = false }
  }, [defaultPlayer])

  useEffect(() => {
    if (!subject.trim()) return
    let current = true
    setLoading(true)
    setError('')
    setGames(undefined)
    void OpeningGames(subject).then((value) => {
      if (current) setGames(value ?? [])
    }).catch((cause: unknown) => {
      if (current) setError(errorMessage(cause))
    }).finally(() => { if (current) setLoading(false) })
    return () => { current = false }
  }, [subject, revision])

  function persist(next: Repertoire) {
    try {
      localStorage.setItem(repertoireKey, JSON.stringify(next))
      setRepertoire(next)
      setLineError('')
      return true
    } catch (cause) {
      setLineError(errorMessage(cause))
      return false
    }
  }

  function addLine() {
    try {
      const label = name.trim()
      if (!label || label.length > 70 || notation.length > 4000 || repertoire.custom.length >= 75) {
        throw new Error('Enter a name of up to 70 characters and a short variation. You can save 75 custom lines.')
      }
      const parsed = importPGN(notation)
      const study = parsed[0]
      if (parsed.length !== 1 || study.initialFen !== DEFAULT_POSITION || study.moves.length < 2 || study.moves.length > 24) {
        throw new Error('Provide one standard opening line with 2 to 24 half-moves.')
      }
      const item = { id: crypto.randomUUID(), name: label, san: study.moves.map((move) => move.san) }
      if (persist({ ...repertoire, [side]: [...repertoire[side], item.id], custom: [...repertoire.custom, item] })) {
        setSelected(item.id)
        setName('')
        setNotation('')
      }
    } catch (cause) { setLineError(errorMessage(cause)) }
  }

  return <div className="settings-stack openings-layout">
    <section className="panel engine-panel opening-position" aria-label={line.name}>
      <OpeningBoard key={line.id + '|' + side} line={line} side={side} />
    </section>
    <section className="panel engine-panel opening-study">
      <h2>{t('openingStudy')}</h2>
      <div className="engine-form">
        <div className="engine-fields">
          <label>{t('openingSide')} <select value={side} onChange={(event) => chooseSide(event.target.value as Color)}>
            <option value="b">{t('openingBlack')}</option><option value="w">{t('openingWhite')}</option>
          </select></label>
          <label>{t('experience')} <select value={level} onChange={(event) => setLevel(Number(event.target.value))}>
            <option value={1}>{t('openingLearning')}</option><option value={2}>{t('openingClub')}</option><option value={3}>{t('openingAdvanced')}</option>
          </select></label>
          <label>{t('openingVariation')} <select value={line.id} onChange={(event) => chooseVariation(event.target.value)}>
            {(['b', 'w'] as const).map((color) => <optgroup key={color} label={t(color === 'b' ? 'openingBlackDefenses' : 'openingWhiteOpenings')}>
              {localizedCatalog.filter((item) => openingSide(item) === color).sort((a, b) => a.level - b.level)
                .map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
            </optgroup>)}
            {repertoire.custom.length > 0 && <optgroup label={t('openingCustom')}>
              {repertoire.custom.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
            </optgroup>}
          </select></label>
        </div>
      </div>
      {suggested && <p>{t('openingSuggested')} <button className="chess-button" onClick={() => setSelected(suggested.id)}>{localizeOpening(suggested, language).name}</button></p>}
      {'idea' in line && <p>{line.idea as string}</p>}
      <div className="engine-actions">
        <button className="chess-button" onClick={() => persist({ ...repertoire, [side]: saved
          ? repertoire[side].filter((id) => id !== line.id) : [...repertoire[side], line.id] })}>{t(saved ? 'openingRemove' : 'openingSave')}</button>
      </div>
    </section>
    <section className="panel engine-panel">
      <h2>{message(language, 'openingRepertoire', { side: t(side === 'w' ? 'openingWhite' : 'openingBlack') })}</h2>
      {lines.filter((item) => repertoire[side].includes(item.id)).map((item) =>
        <button className="chess-button" key={item.id} onClick={() => setSelected(item.id)}>{item.name}</button>)}
      <details>
        <summary>{t('openingAddCustom')}</summary>
        <div className="engine-form">
          <label>{t('openingName')} <input value={name} maxLength={70} onChange={(event) => setName(event.target.value)} /></label>
          <label>{t('openingPGN')} <textarea className="chess-field" value={notation} maxLength={4000} rows={3}
            onChange={(event) => setNotation(event.target.value)} /></label>
          <div className="engine-actions"><button className="chess-button" onClick={addLine}>{t('openingSaveVariation')}</button></div>
        </div>
      </details>
      {lineError && <p role="alert">{lineError}</p>}
    </section>
    <section className="panel engine-panel">
      <h2>{t('openingResults')}</h2>
      <form className="engine-form" onSubmit={(event) => { event.preventDefault(); setSubject(player.trim()); setRevision((value) => value + 1) }}>
        <label>{t('openingPlayer')} <input maxLength={100} value={player} onChange={(event) => setPlayer(event.target.value)} /></label>
        <div className="engine-actions"><button className="chess-button" disabled={!player.trim() || loading}>{t('openingLoad')}</button></div>
      </form>
      {loading && <p role="status">{t('openingFinding')}</p>}
      {error && <p role="alert">{error}</p>}
      {games && <p>{message(language, 'openingSample', { player: subject, count: 40 })}</p>}
      {games && !stats.size && <p>{t('openingNoResults')}</p>}
      {[...stats].map(([id, row]) => <div key={id}>
        <strong>{localizedCatalog.find((item) => item.id === id)?.name ?? t('openingUnrecognized')}</strong>
        <p>{message(language, 'openingRecord', { wins: row.wins, draws: row.draws, losses: row.losses })}</p>
      </div>)}
      {selectedStats && <DepartureList key={subject + '|' + side + '|' + line.id} line={line} games={selectedStats.games} ready={ready} />}
    </section>
  </div>
}
