import type { PieceExercise } from './PieceLesson'

export const knightExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/3P4/3NP3/8/8/K7 w - - 0 1',
    target: 'f5',
    instruction: 'Move the white knight two squares right and one up to f5.',
    explanation: 'The knight jumped past the nearby pawns. Only the square where it lands needs to be clear or hold an opponent’s piece.',
  },
  {
    fen: '7k/8/4b3/3P4/3NP3/8/8/K7 w - - 0 1',
    target: 'e6',
    instruction: 'Use the white knight to capture the black bishop.',
    explanation: 'The knight moved two squares up and one right, landing on the bishop.',
  },
]

export const queenExercises: readonly PieceExercise[] = [
  {
    fen: '8/7k/8/8/3Q4/8/8/K7 w - - 0 1',
    target: 'g4',
    instruction: 'Move the white queen along the row to g4.',
    explanation: 'The queen stayed on the same row, just as a rook can.',
  },
  {
    fen: '8/7k/5n2/8/3Q4/8/8/K7 w - - 0 1',
    target: 'f6',
    instruction: 'Use the white queen to capture the black knight diagonally.',
    explanation: 'The queen followed a diagonal, just as a bishop can.',
  },
]

export const kingExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/7p/8/8/8/8/K7 w - - 0 1',
    target: 'b2',
    instruction: 'Move the white king one square diagonally up and right to b2.',
    explanation: 'The king can step diagonally, sideways, forward, or backward.',
  },
  {
    fen: '7k/8/7p/8/8/8/8/K1b5 w - - 0 1',
    target: 'a2',
    instruction: 'Move the white king straight up to a2. Look at which nearby squares are available.',
    explanation: 'The bishop attacks b2. The rules prevent the king from stepping onto that square.',
  },
]

export const pawnExercises: readonly PieceExercise[] = [
  {
    fen: '7k/8/8/8/8/8/3P4/K7 w - - 0 1',
    target: 'd4',
    instruction: 'Move the white pawn two squares up to d4.',
    explanation: 'A pawn can move two squares on its first move if both squares are empty.',
  },
  {
    fen: '7k/8/8/3pn3/3P4/8/8/K7 w - - 0 1',
    target: 'e5',
    instruction: 'Use the white pawn to capture the black knight.',
    explanation: 'The pawn captured one square diagonally forward. The pawn directly ahead blocks a straight move.',
  },
]
