import { useEffect, useRef, useState, type ReactNode } from 'react'
import { ClipboardPaste, FolderOpen, X } from 'lucide-react'
import { ClipboardGetText } from '../../wailsjs/runtime/runtime'
import { errorMessage, maxPGNBytes } from './study'

export function Dialog({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    dialog.current?.showModal()
  }, [])

  return (
    <dialog ref={dialog} className="chess-dialog" aria-label={title} onCancel={(event) => { event.preventDefault(); onClose() }}>
      <header className="dialog-heading">
        <h2>{title}</h2>
        <button className="chess-icon-button" type="button" onClick={onClose} aria-label="Close dialog"><X size={18} /></button>
      </header>
      {children}
    </dialog>
  )
}

type Props = {
  kind: 'PGN' | 'FEN'
  onClose: () => void
  onImport: (text: string) => void | Promise<void>
}

export function NotationDialog({ kind, onClose, onImport }: Props) {
  const [text, setText] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)
  const field = useRef<HTMLTextAreaElement>(null)

  async function readFile(file?: File) {
    if (!file) return
    setError('')
    if (file.size > maxPGNBytes) {
      setError('PGN files can be up to 4 MiB.')
      return
    }
    setBusy(true)
    try {
      const bytes = await file.arrayBuffer()
      let content: string
      try {
        content = new TextDecoder('utf-8', { fatal: true }).decode(bytes)
      } catch {
        content = new TextDecoder('windows-1252').decode(bytes)
      }
      setText(content)
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      setBusy(false)
    }
  }

  async function paste() {
    setError('')
    try {
      const value = await ClipboardGetText()
      if (!value.trim()) throw new Error('The clipboard is empty.')
      if (new TextEncoder().encode(value).length > maxPGNBytes) throw new Error('Clipboard text exceeds 4 MiB.')
      setText(value)
      field.current?.focus()
    } catch (cause) {
      setError(errorMessage(cause))
    }
  }

  async function submit(event: React.SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    setBusy(true)
    try {
      await onImport(text)
      onClose()
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog title={'Import ' + kind} onClose={() => { if (!busy) onClose() }}>
      <form className="notation-form" onSubmit={submit}>
        <div className="chess-toolbar">
          {kind === 'PGN' && (
            <>
              <input ref={fileInput} type="file" accept=".pgn,.txt" hidden onChange={(event) => {
                void readFile(event.target.files?.[0])
                event.target.value = ''
              }} />
              <button className="chess-button" type="button" disabled={busy} onClick={() => fileInput.current?.click()}>
                <FolderOpen size={16} /> Open PGN file
              </button>
            </>
          )}
          <button className="chess-button" type="button" disabled={busy} onClick={() => void paste()}>
            <ClipboardPaste size={16} /> Paste from clipboard
          </button>
        </div>
        <label className="field-label" htmlFor="notation-text">{kind === 'PGN' ? 'PGN text' : 'FEN position'}</label>
        <textarea ref={field} id="notation-text" className="chess-field notation-text" rows={kind === 'PGN' ? 7 : 3}
          value={text} maxLength={kind === 'PGN' ? maxPGNBytes : 512} spellCheck={false} disabled={busy}
          autoFocus onChange={(event) => setText(event.target.value)} />
        {error && <p className="chess-message error" role="alert">{error}</p>}
        <footer className="dialog-actions">
          <button className="chess-button" type="button" disabled={busy} onClick={onClose}>Cancel</button>
          <button className="chess-button primary" type="submit" disabled={busy || !text.trim()}>{busy ? 'Working…' : 'Import ' + kind}</button>
        </footer>
      </form>
    </Dialog>
  )
}
