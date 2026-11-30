import type { Move } from 'chess.js'
import { colorName, pieceNames } from './study.ts'

export function describeTeachingMove(move: Move) {
  const piece = colorName(move.color).toLowerCase() + ' ' + pieceNames[move.piece]
  const captured = move.captured && colorName(move.color === 'w' ? 'b' : 'w').toLowerCase() + ' ' + pieceNames[move.captured]
  let instruction = 'Move the ' + piece + ' from yellow to green.'
  const notes: string[] = []
  if (move.isKingsideCastle() || move.isQueensideCastle()) {
    notes.push('This is castling. Move the king two squares. The rook moves next to it automatically.')
  } else if (move.isEnPassant()) {
    notes.push('The green square is empty. Your pawn captures the ' + captured + ' beside its starting square.')
  } else if (captured) {
    instruction = 'Take the ' + captured + ' on green with the ' + piece + ' on yellow.'
  }
  if (move.promotion) {
    notes.push('When the pawn reaches green, choose a ' + pieceNames[move.promotion] + '.')
  }
  if (move.piece === 'n') {
    notes.push('The knight jumps in an L shape and can jump over pieces.')
    if (move.from[1] === (move.color === 'w' ? '1' : '8') && move.to[1] !== move.from[1]) {
      notes.push('This brings the knight off the back row.')
    }
  }
  if (move.san.endsWith('#')) notes.push('This is checkmate and wins the game.')
  else if (move.san.endsWith('+')) notes.push('This attacks the other king and puts it in check.')
  if (!notes.length && /^(d4|d5|e4|e5)$/.test(move.to)) notes.push('This puts the piece in the center of the board.')
  return { instruction, explanation: notes.join(' '), san: move.san }
}
