import { ArrowLeft, ArrowUpRight } from 'lucide-react'
import { lessonGroups, type Lesson } from '../navigation'
import { message, type Message } from '../localization'
import { usePreferences } from '../preferencesContext'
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
      rule="lessonRookRule" />
    case 'bishop': return <PieceLesson piece="b" exercises={bishopExercises}
      rule="lessonBishopRule" />
    case 'pieces': return <PieceLessons />
    case 'special-moves': return <PieceLessons group="special" />
    case 'check-lesson': return <CheckLesson />
    case 'tactics-lessons': return <PieceLessons group="tactics" />
    case 'opening-principles': return <PieceLessons group="openings" />
    case 'rook-mate-lesson': return <PieceLessons group="endgames" />
  }
}

export function LessonsChapter({ lesson }: { lesson?: Lesson }) {
  const { preferences: { language } } = usePreferences()
  const t = (key: Message) => message(language, key)
  if (lesson) return <div className="dashboard-stack">
    <div className="coordinate-actions">
      <a className="chess-button" href="#lessons"><ArrowLeft size={16} aria-hidden="true" /> {t('allLessons')}</a>
    </div>
    <div><h2>{t(lesson.label)}</h2><p className="card-note">{t(lesson.summary)}</p></div>
    <LessonBoard key={lesson.id} id={lesson.id} />
  </div>

  return <div className="dashboard-stack">
    {lessonGroups.map(({ label, items }) => <section key={label} className="panel insight-card lesson-group" aria-label={t(label)}>
      <h2>{t(label)}</h2>
      <ul className="lesson-list">
        {items.map((item) => <li key={item.id}>
          <a href={'#lessons/' + item.id}>
            <span><strong>{t(item.label)}</strong><small>{t(item.summary)}</small></span>
            <ArrowUpRight size={16} aria-hidden="true" />
          </a>
        </li>)}
      </ul>
    </section>)}
  </div>
}
