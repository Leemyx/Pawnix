import type { Move } from 'chess.js'
import { message, type Language, type Message } from '../localization.ts'
import { boardPieceNames, promotionNames } from './pieceLabels.ts'

export function describeTeachingMove(move: Move, language: Language = 'en') {
  const t = (key: Message, parameters?: Record<string, string>) => message(language, key, parameters)
  const piece = t(boardPieceNames[move.color][move.piece]).toLocaleLowerCase(language)
  const opponent = move.color === 'w' ? 'b' : 'w'
  const captured = move.captured && t(boardPieceNames[opponent][move.captured]).toLocaleLowerCase(language)
  let instruction = t('teachMove', { piece })
  const notes: string[] = []
  if (move.isKingsideCastle() || move.isQueensideCastle()) {
    notes.push(t('teachCastle'))
  } else if (move.isEnPassant()) {
    notes.push(t('teachEnPassant', { captured: captured ?? '' }))
  } else if (captured) {
    instruction = t('teachCapture', { captured, piece })
  }
  if (move.promotion && move.promotion in promotionNames) {
    notes.push(t('teachPromotion', { piece: t(promotionNames[move.promotion as keyof typeof promotionNames]) }))
  }
  if (move.piece === 'n') {
    notes.push(t('teachKnight'))
    if (move.from[1] === (move.color === 'w' ? '1' : '8') && move.to[1] !== move.from[1]) {
      notes.push(t('teachBackRow'))
    }
  }
  if (move.san.endsWith('#')) notes.push(t('teachMate'))
  else if (move.san.endsWith('+')) notes.push(t('teachCheck'))
  if (!notes.length && /^(d4|d5|e4|e5)$/.test(move.to)) notes.push(t('teachCenter'))
  return { instruction, explanation: notes.join(' '), san: move.san }
}
