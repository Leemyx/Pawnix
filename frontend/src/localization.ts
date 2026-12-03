export const languages = ['en', 'ro', 'ru'] as const
export type Language = typeof languages[number]

export const languageNames: Record<Language, string> = { en: 'English', ro: 'Română', ru: 'Русский' }

const english = {
  overview: 'Overview', games: 'My Games', analysis: 'Analysis Lab', coach: 'Coach',
  lessons: 'Lessons', replay: 'Mistake Replay', training: 'Daily Training', play: 'Play vs AI',
  openings: 'Openings', profile: 'Player Profile', statistics: 'Statistics', settings: 'Settings',
  workspace: 'Workspace', trainingGroup: 'Training', manage: 'Manage', language: 'Language',
  offlineWorkspace: 'Offline workspace', skipContent: 'Skip to content', mainNavigation: 'Main navigation',
  settingsCategories: 'Settings categories', general: 'General', engines: 'Engines', storage: 'Storage',
  analysisSettings: 'Analysis',
  welcome: 'Get started', setup: 'Setup', restartSetup: 'Restart setup', resumeSetup: 'Resume setup',
  experience: 'Chess experience', stockfish: 'Stockfish', account: 'Chess.com username',
  import: 'Import a game', performance: 'Performance', model: 'LM Studio', lesson: 'First lesson',
  setupStep: 'Step {current} of {total}', next: 'Continue', back: 'Back', finishSetup: 'Finish setup',
  skipStep: 'Skip step', exitSetup: 'Exit setup', experienceQuestion: 'How familiar are you with chess?',
  new: 'Complete beginner', beginner: 'Beginner', intermediate: 'Intermediate', advanced: 'Advanced',
  stockfishHelp: 'Stockfish checks moves and analyzes games. If it is missing, choose the executable from your extracted Stockfish folder. Lessons work without an engine.',
  accountHelp: 'Save a username if you want to import completed Chess.com games later.',
  invalidUsername: 'Use letters, numbers, underscores or hyphens.',
  importHelp: 'Import a PGN file, paste a game, or sync completed Chess.com games.', importPGN: 'Import PGN',
  performanceHelp: 'Battery Saver uses a smaller search budget. Balanced is suitable for everyday analysis. Choose Maximum Performance for deeper searches when plugged in.',
  performanceProfile: 'Performance profile', chooseProfile: 'Choose a profile', batterySaver: 'Battery Saver',
  balanced: 'Balanced', maximumPerformance: 'Maximum Performance',
  modelHelp: 'LM Studio can add optional explanations. The Offline Coach is available without it.',
  lessonHelp: 'Find a square by following the letters and numbers around the board.',
  practiceBoard: 'Practice board', findSquare: 'Find square {square}',
  coordinateHelp: 'Start with the letter along the bottom. Follow its column to the number marked on the left.',
  foundSquare: 'Correct. You found {square}.', incorrectSquare: 'You picked {square}. Try again.',
  chooseSquare: 'Choose a square on the board.', showCoordinates: 'Show letters and numbers',
  flipBoard: 'Flip board', nextSquare: 'Next square',
} as const
export type Message = keyof typeof english

export const catalogs: Record<Language, Partial<Record<Message, string>>> = {
  en: english,
  ro: {
    overview: 'Prezentare generală', games: 'Partidele mele', analysis: 'Laborator de analiză', coach: 'Antrenor',
    lessons: 'Lecții', replay: 'Reia greșelile', training: 'Antrenament zilnic', play: 'Joacă împotriva motorului',
    openings: 'Deschideri', profile: 'Profilul jucătorului', statistics: 'Statistici', settings: 'Setări',
    workspace: 'Spațiu de lucru', trainingGroup: 'Antrenament', manage: 'Administrare', language: 'Limbă',
    offlineWorkspace: 'Spațiu de lucru offline', skipContent: 'Sari la conținut', mainNavigation: 'Navigare principală',
    settingsCategories: 'Categorii de setări', general: 'General', engines: 'Motoare', storage: 'Stocare',
    analysisSettings: 'Analiză',
    welcome: 'Primii pași', setup: 'Configurare', restartSetup: 'Repornește configurarea', resumeSetup: 'Reia configurarea',
    experience: 'Experiență la șah', stockfish: 'Stockfish', account: 'Nume de utilizator Chess.com',
    import: 'Importă o partidă', performance: 'Performanță', model: 'LM Studio', lesson: 'Prima lecție',
    setupStep: 'Pasul {current} din {total}', next: 'Continuă', back: 'Înapoi', finishSetup: 'Finalizează configurarea',
    skipStep: 'Sari peste pas', exitSetup: 'Ieși din configurare', experienceQuestion: 'Cât de familiar ești cu șahul?',
    new: 'Începător absolut', beginner: 'Începător', intermediate: 'Intermediar', advanced: 'Avansat',
    stockfishHelp: 'Stockfish verifică mutările și analizează partidele. Dacă lipsește, alege executabilul din folderul în care ai dezarhivat Stockfish. Lecțiile funcționează și fără motor.',
    accountHelp: 'Salvează numele de utilizator dacă vrei să imporți mai târziu partide încheiate de pe Chess.com.',
    invalidUsername: 'Folosește litere, cifre, liniuțe sau caractere de subliniere.',
    importHelp: 'Importă un fișier PGN, lipește o partidă sau sincronizează partidele încheiate de pe Chess.com.', importPGN: 'Importă PGN',
    performanceHelp: 'Economisirea bateriei reduce timpul de analiză. Profilul Echilibrat este potrivit pentru analiza zilnică. Alege Performanță maximă pentru o analiză mai profundă când laptopul este conectat la priză.',
    performanceProfile: 'Profil de performanță', chooseProfile: 'Alege un profil', batterySaver: 'Economisirea bateriei',
    balanced: 'Echilibrat', maximumPerformance: 'Performanță maximă',
    modelHelp: 'LM Studio poate oferi explicații suplimentare. Antrenorul offline funcționează și fără el.',
    lessonHelp: 'Găsește un pătrat folosind literele și cifrele de pe marginea tablei.',
    practiceBoard: 'Tablă de antrenament', findSquare: 'Găsește pătratul {square}',
    coordinateHelp: 'Pornește de la litera de jos. Urmează coloana ei până la numărul din stânga.',
    foundSquare: 'Corect. Ai găsit pătratul {square}.', incorrectSquare: 'Ai ales pătratul {square}. Încearcă din nou.',
    chooseSquare: 'Alege un pătrat de pe tablă.', showCoordinates: 'Arată literele și cifrele',
    flipBoard: 'Întoarce tabla', nextSquare: 'Următorul pătrat',
  },
  ru: {
    overview: 'Обзор', games: 'Мои партии', analysis: 'Анализ позиций', coach: 'Тренер',
    lessons: 'Уроки', replay: 'Разбор ошибок', training: 'Ежедневная тренировка', play: 'Игра с компьютером',
    openings: 'Дебюты', profile: 'Профиль игрока', statistics: 'Статистика', settings: 'Настройки',
    workspace: 'Рабочая область', trainingGroup: 'Тренировка', manage: 'Управление', language: 'Язык',
    offlineWorkspace: 'Автономная рабочая область', skipContent: 'Перейти к содержанию', mainNavigation: 'Основная навигация',
    settingsCategories: 'Категории настроек', general: 'Общие', engines: 'Движки', storage: 'Хранилище',
    analysisSettings: 'Анализ',
    welcome: 'Первые шаги', setup: 'Настройка', restartSetup: 'Начать настройку заново', resumeSetup: 'Продолжить настройку',
    experience: 'Опыт игры в шахматы', stockfish: 'Stockfish', account: 'Имя пользователя Chess.com',
    import: 'Импорт партии', performance: 'Производительность', model: 'LM Studio', lesson: 'Первый урок',
    setupStep: 'Шаг {current} из {total}', next: 'Продолжить', back: 'Назад', finishSetup: 'Завершить настройку',
    skipStep: 'Пропустить шаг', exitSetup: 'Выйти из настройки', experienceQuestion: 'Насколько хорошо вы знакомы с шахматами?',
    new: 'Играю впервые', beginner: 'Начинающий', intermediate: 'Средний уровень', advanced: 'Продвинутый уровень',
    stockfishHelp: 'Stockfish проверяет ходы и анализирует партии. Если движок не найден, выберите исполняемый файл в папке, куда вы распаковали Stockfish. Уроки работают и без движка.',
    accountHelp: 'Сохраните имя пользователя, если хотите позже импортировать завершённые партии с Chess.com.',
    invalidUsername: 'Используйте латинские буквы, цифры, дефисы или знаки подчёркивания.',
    importHelp: 'Импортируйте файл PGN, вставьте партию или синхронизируйте завершённые партии с Chess.com.', importPGN: 'Импорт PGN',
    performanceHelp: 'Экономия заряда сокращает время анализа. Сбалансированный профиль подходит для повседневного анализа. Выберите максимальную производительность для более глубокого анализа при питании от сети.',
    performanceProfile: 'Профиль производительности', chooseProfile: 'Выберите профиль', batterySaver: 'Экономия заряда',
    balanced: 'Сбалансированный', maximumPerformance: 'Максимальная производительность',
    modelHelp: 'LM Studio может дать дополнительные пояснения. Автономный тренер работает и без него.',
    lessonHelp: 'Найдите клетку по буквам и цифрам по краям доски.',
    practiceBoard: 'Тренировочная доска', findSquare: 'Найдите клетку {square}',
    coordinateHelp: 'Начните с буквы внизу. Следуйте по её столбцу до числа слева.',
    foundSquare: 'Верно. Вы нашли клетку {square}.', incorrectSquare: 'Вы выбрали клетку {square}. Попробуйте ещё раз.',
    chooseSquare: 'Выберите клетку на доске.', showCoordinates: 'Показывать буквы и цифры',
    flipBoard: 'Перевернуть доску', nextSquare: 'Следующая клетка',
  },
}

export function message(language: Language, key: Message, parameters?: Readonly<Record<string, string | number>>) {
  const locale = languages.includes(language) ? language : 'en'
  const template = catalogs[locale][key] ?? english[key]
  return parameters ? template.replace(/\{(\w+)\}/g, (token, name: string) => {
    const value = Object.hasOwn(parameters, name) ? parameters[name] : undefined
    if (value === undefined) return token
    return typeof value === 'number' ? new Intl.NumberFormat(locale).format(value) : value
  }) : template
}
