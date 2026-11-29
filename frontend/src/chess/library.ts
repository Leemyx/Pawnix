import { SaveGames } from '../../wailsjs/go/main/App'
import type { storage } from '../../wailsjs/go/models'
import { gameRecord, importPGN } from './study'

export async function storePGN(text: string) {
  const studies = importPGN(text)
  const result = await SaveGames(studies.map(gameRecord))
  return { study: studies[0], result }
}

export function importMessage(result: storage.ImportResult) {
  const added = result.added === 1 ? '1 game saved.' : result.added + ' games saved.'
  const skipped = result.duplicates === 1 ? '1 duplicate skipped.' : result.duplicates + ' duplicates skipped.'
  return [result.added ? added : '', result.duplicates ? skipped : ''].filter(Boolean).join(' ')
}
