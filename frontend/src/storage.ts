import { useEffect, useState } from 'react'
import { StorageStatus } from '../wailsjs/go/main/App'
import type { storage } from '../wailsjs/go/models'

export type StorageState =
  | { kind: 'loading' }
  | { kind: 'ready'; status: storage.Status }
  | { kind: 'error'; message: string }

export function useStorageStatus() {
  const [state, setState] = useState<StorageState>({ kind: 'loading' })

  useEffect(() => {
    let active = true

    async function readStatus() {
      try {
        const status = await StorageStatus()
        if (active) setState({ kind: 'ready', status })
      } catch (error) {
        const message = typeof error === 'string' ? error : error instanceof Error ? error.message : 'Could not read database status.'
        if (active) setState({ kind: 'error', message })
      }
    }

    void readStatus()
    return () => { active = false }
  }, [])

  return state
}
