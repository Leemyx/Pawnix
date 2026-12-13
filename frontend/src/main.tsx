import { createRoot } from 'react-dom/client'
import { App } from './App'
import './style.css'
import './chess/chess.css'
import './workspace.css'
import './studio.css'

createRoot(document.getElementById('root')!).render(<App />)
