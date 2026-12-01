import type { Square } from 'chess.js'

export const rookExercises: readonly {
  fen: string
  target: Square
  instruction: string
  explanation: string
}[] = [
  {
    fen: '7k/8/8/8/3R4/8/8/K7 w - - 0 1',
    target: 'd7',
    instruction: 'Select the white rook and move it straight up to d7.',
    explanation: 'The rook stayed in the same column, marked with the letter d.',
  },
  {
    fen: '7k/8/8/8/3R4/8/8/K7 w - - 0 1',
    target: 'g4',
    instruction: 'Select the white rook and move it right to g4.',
    explanation: 'The rook stayed on the same row, marked with the number 4.',
  },
  {
    fen: '7k/8/3n4/8/3R4/3P4/8/K7 w - - 0 1',
    target: 'd6',
    instruction: 'Use the white rook to capture the black knight. Select the rook, then select the knight.',
    explanation: 'The rook landed on the knight’s square and removed it. The white pawn below the rook blocks its path in that direction.',
  },
]
