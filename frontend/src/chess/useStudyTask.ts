import { useEffect, useRef, useState } from 'react'
import { CancelStudyTask } from '../../wailsjs/go/main/App'
import { errorMessage } from './study'

export function useStudyTask<T>() {
  const active = useRef<string | undefined>(undefined)
  const [result, setResult] = useState<T>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => () => {
    if (active.current) void CancelStudyTask(active.current).catch(() => {})
    active.current = undefined
  }, [])

  function cancel() {
    const id = active.current
    active.current = undefined
    setBusy(false)
    if (id) void CancelStudyTask(id).catch(() => {})
  }

  async function run(operation: (id: string) => Promise<T>) {
    if (active.current) return
    const id = crypto.randomUUID()
    active.current = id
    setResult(undefined)
    setError('')
    setBusy(true)
    try {
      const value = await operation(id)
      if (active.current === id) setResult(value)
    } catch (cause) {
      if (active.current === id) setError(errorMessage(cause))
    } finally {
      if (active.current === id) {
        active.current = undefined
        setBusy(false)
      }
    }
  }

  return { result, error, busy, run, cancel }
}
