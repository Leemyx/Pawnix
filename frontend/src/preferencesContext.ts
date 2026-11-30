import { createContext, useContext } from 'react'
import { defaultPreferences, type Preferences } from './preferences'

export const PreferencesContext = createContext<{ preferences: Preferences; update: (change: Partial<Preferences>) => void }>({
  preferences: defaultPreferences, update: () => {},
})

export const usePreferences = () => useContext(PreferencesContext)
