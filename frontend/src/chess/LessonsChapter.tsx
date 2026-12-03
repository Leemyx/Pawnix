import { ArrowLeft, ArrowUpRight } from 'lucide-react'
import { lessonGroups, type Lesson } from '../navigation'
import { CoordinateTrainer } from './CoordinateTrainer'
import { PieceLesson } from './PieceLesson'
import { PieceLessons } from './PieceLessons'
import { CheckLesson } from './CheckLesson'
import { rookExercises } from './rookExercises'
import { bishopExercises } from './bishopExercises'

function LessonBoard({ id }: { id: Lesson['id'] }) {
  switch (id) {
    case 'coordinates': return <CoordinateTrainer />
    case 'rook': return <PieceLesson piece="r" exercises={rookExercises}
      rule="A rook moves in a straight line along a row or column. Pieces in its path stop it." />
    case 'bishop': return <PieceLesson piece="b" exercises={bishopExercises}
      rule="A bishop moves diagonally and stays on the same square color. Pieces in its path stop it." />
    case 'pieces': return <PieceLessons />
    case 'special-moves': return <PieceLessons group="special" />
    case 'check-lesson': return <CheckLesson />
    case 'tactics-lessons': return <PieceLessons group="tactics" />
    case 'opening-principles': return <PieceLessons group="openings" />
    case 'rook-mate-lesson': return <PieceLessons group="endgames" />
  }
}

export function LessonsChapter({ lesson }: { lesson?: Lesson }) {
  if (lesson) return <div className="dashboard-stack">
    <div className="coordinate-actions">
      <a className="chess-button" href="#lessons"><ArrowLeft size={16} aria-hidden="true" /> All lessons</a>
    </div>
    <div><h2>{lesson.label}</h2><p className="card-note">{lesson.summary}</p></div>
    <LessonBoard key={lesson.id} id={lesson.id} />
  </div>

  return <div className="dashboard-stack">
    {lessonGroups.map(({ label, items }) => <section key={label} className="panel insight-card lesson-group" aria-label={label}>
      <h2>{label}</h2>
      <ul className="lesson-list">
        {items.map((item) => <li key={item.id}>
          <a href={'#lessons/' + item.id}>
            <span><strong>{item.label}</strong><small>{item.summary}</small></span>
            <ArrowUpRight size={16} aria-hidden="true" />
          </a>
        </li>)}
      </ul>
    </section>)}
  </div>
}
