import type { Language } from '../localization'

type OpeningCopy = { name: string; idea: string }

export const openingTranslations: Readonly<Record<string, Record<Exclude<Language, 'en'>, OpeningCopy>>> = {
  'italian': {
    ro: { name: "Partida italiană", idea: "Nebunul pune presiune pe f7. Cu c3 și d3, Albul pregătește d4. Ambele tabere pot face rocada înainte de a deschide centrul." },
    ru: { name: "Итальянская партия", idea: "Слон нацеливается на f7. Ходы c3 и d3 готовят d4. Обе стороны могут рокировать перед вскрытием центра." },
  },
  'ruy': {
    ro: { name: "Partida spaniolă", idea: "Bb5 pune presiune pe calul care apără e5. Albul pregătește c3 și d4. Negrul câștigă spațiu pe flancul damei și susține e5." },
    ru: { name: "Испанская партия", idea: "Bb5 давит на коня, защищающего e5. Белые готовят c3 и d4. Чёрные захватывают пространство на ферзевом фланге и укрепляют e5." },
  },
  'scotch': {
    ro: { name: "Partida scoțiană", idea: "Albul deschide devreme centrul și dezvoltă piesele în jurul calului de pe d4. Negrul atacă e4 și poate lega calul de pe c3." },
    ru: { name: "Шотландская партия", idea: "Белые рано вскрывают центр и развивают фигуры вокруг коня на d4. Чёрные атакуют e4 и могут связать коня на c3." },
  },
  'sicilian': {
    ro: { name: "Apărarea siciliană", idea: "Negrul schimbă pionul c pe pionul d și obține o coloană c semideschisă și mai mulți pioni în centru. Albul se dezvoltă rapid și folosește spațiul câștigat prin e4." },
    ru: { name: "Сицилианская защита", idea: "Размен пешки c на пешку d даёт чёрным полуоткрытую вертикаль c и пешечное большинство в центре. Белые быстро развиваются и используют пространство после e4." },
  },
  'najdorf': {
    ro: { name: "Apărarea siciliană · Varianta Najdorf", idea: "Mutarea a6 controlează b5 și pregătește expansiunea pe flancul damei. După e5, Albul retrage calul și poate încerca să ocupe d5." },
    ru: { name: "Сицилианская защита · Вариант Найдорфа", idea: "Ход a6 контролирует b5 и готовит расширение на ферзевом фланге. После e5 белые отводят коня и могут использовать поле d5." },
  },
  'french': {
    ro: { name: "Apărarea franceză", idea: "Negrul atacă baza lanțului de pioni de pe d4 cu c5. Albul susține d4 și își dezvoltă piesele înainte de a avansa pe flancul regelui." },
    ru: { name: "Французская защита", idea: "Чёрные ходом c5 атакуют основание пешечной цепи на d4. Белые укрепляют d4 и развивают фигуры перед наступлением на королевском фланге." },
  },
  'caro': {
    ro: { name: "Apărarea Caro–Kann", idea: "Negrul pregătește d5 și scoate nebunul de câmpuri albe înainte de e6. Albul poate câștiga timp atacând nebunul în timp ce își dezvoltă piesele." },
    ru: { name: "Защита Каро–Канн", idea: "Чёрные готовят d5 и выводят белопольного слона до e6. Белые могут выиграть темп, напав на слона развивающим ходом." },
  },
  'scandi': {
    ro: { name: "Apărarea scandinavă", idea: "Negrul atacă imediat pionul de pe e4. Albul câștigă timp atacând dama cu Nc3 și poate ocupa centrul cu d4." },
    ru: { name: "Скандинавская защита", idea: "Чёрные сразу атакуют пешку e4. Белые выигрывают темп ходом Nc3 с нападением на ферзя и могут занять центр ходом d4." },
  },
  'qg': {
    ro: { name: "Gambitul damei refuzat", idea: "Pionul c al Albului atacă d5. Negrul susține d5 și face rocada, apoi pregătește de obicei c5 sau e5 pentru a elibera nebunul de pe c8." },
    ru: { name: "Отказанный ферзевый гамбит", idea: "Пешка c белых атакует d5. Чёрные укрепляют d5 и рокируют, затем обычно готовят c5 или e5, чтобы освободить слона c8." },
  },
  'slav': {
    ro: { name: "Apărarea slavă", idea: "Negrul susține d5 cu c6 și păstrează liber nebunul de pe c8. După captura pe c4, a4 îngreunează apărarea pionului prin b5." },
    ru: { name: "Славянская защита", idea: "Чёрные укрепляют d5 ходом c6 и оставляют слону c8 выход. После взятия на c4 ход a4 мешает удержать пешку с помощью b5." },
  },
  'kid': {
    ro: { name: "Apărarea indiană a regelui", idea: "Negrul îi permite Albului să construiască un centru larg, apoi îl atacă prin e5 sau c5. Dacă centrul se închide, Albul își poate folosi spațiul pe flancul damei." },
    ru: { name: "Староиндийская защита", idea: "Чёрные позволяют белым построить широкий центр, а затем атакуют его ходом e5 или c5. Если центр закрывается, белые могут использовать пространство на ферзевом фланге." },
  },
  'english': {
    ro: { name: "Deschiderea engleză", idea: "Albul controlează d5 de pe flanc și dezvoltă nebunul pe diagonala lungă. Negrul ocupă centrul cu e5 și d5." },
    ru: { name: "Английское начало", idea: "Белые контролируют d5 с фланга и выводят слона на длинную диагональ. Чёрные занимают центр ходами e5 и d5." },
  },
  'london': {
    ro: { name: "Sistemul Londra", idea: "Albul scoate nebunul înainte de a închide lanțul de pioni cu e3 și c3. Negrul poate ataca centrul cu c5 înainte ca Albul să-și termine dezvoltarea." },
    ru: { name: "Лондонская система", idea: "Белые выводят слона до построения цепи пешек ходами e3 и c3. Чёрные могут ударить по центру ходом c5 до завершения развития белых." },
  },
  'pirc': {
    ro: { name: "Apărarea Pirc", idea: "Negrul dezvoltă nebunul pe diagonala lungă și face rocada, apoi caută să atace centrul larg al Albului." },
    ru: { name: "Защита Пирца — Уфимцева", idea: "Чёрные выводят слона на длинную диагональ и рокируют, затем ищут способ атаковать широкий центр белых." },
  },
  'alekhine': {
    ro: { name: "Apărarea Alehin", idea: "Negrul invită pionul e să avanseze, apoi îl atacă prin d6. Își dezvoltă nebunul înainte de e6." },
    ru: { name: "Защита Алехина", idea: "Чёрные провоцируют продвижение пешки e и атакуют её ходом d6. Слона развивают до e6." },
  },
  'dragon': {
    ro: { name: "Apărarea siciliană · Varianta Dragonului", idea: "Nebunul negru ajunge pe g7, pe diagonala lungă. Negrul face rocada devreme și urmărește planul Albului pe flancul regelui." },
    ru: { name: "Сицилианская защита · Вариант дракона", idea: "Чёрные выводят слона на g7, на длинную диагональ. Важно вовремя рокировать и следить за планом белых на королевском фланге." },
  },
  'nimzo': {
    ro: { name: "Apărarea nimzo-indiană", idea: "Nebunul leagă calul alb de rege. Negrul poate face rocada și poate contesta centrul cu d5." },
    ru: { name: "Защита Нимцовича", idea: "Слон связывает белого коня, прикрывающего короля. Чёрные могут рокировать и оспорить центр ходом d5." },
  },
  'dutch': {
    ro: { name: "Apărarea olandeză", idea: "Pionul f controlează e4. Negrul dezvoltă piesele de pe flancul regelui și face rocada înainte de a avansa alți pioni." },
    ru: { name: "Голландская защита", idea: "Пешка f контролирует e4. Чёрные развивают фигуры королевского фланга и рокируют перед дальнейшим продвижением пешек." },
  },
  'grunfeld': {
    ro: { name: "Apărarea Grünfeld", idea: "Albul construiește un centru larg. Nebunul negru și un c5 ulterior pot pune presiune pe d4." },
    ru: { name: "Защита Грюнфельда", idea: "Белые строят широкий пешечный центр. Чёрный слон и последующий ход c5 могут создать давление на d4." },
  },
  'vienna': {
    ro: { name: "Partida vieneză", idea: "Albul dezvoltă ambii cai și nebunul. Pionul d susține centrul, iar piesele de pe flancul regelui pregătesc rocada." },
    ru: { name: "Венская партия", idea: "Белые развивают обоих коней и слона. Пешка d укрепляет центр, а фигуры королевского фланга готовят рокировку." },
  },
  'evans': {
    ro: { name: "Partida italiană · Gambitul Evans", idea: "Albul oferă pionul b pentru a câștiga timp atacând nebunul și a construi un centru cu c3 și d4." },
    ru: { name: "Итальянская партия · Гамбит Эванса", idea: "Белые жертвуют пешку b, чтобы выиграть время нападением на слона и построить центр ходами c3 и d4." },
  },
  'catalan': {
    ro: { name: "Deschiderea catalană", idea: "Nebunul alb controlează diagonala lungă de pe g2. Albul își dezvoltă piesele și face rocada înainte de a pune presiune pe centru." },
    ru: { name: "Каталонское начало", idea: "Белый слон на g2 контролирует длинную диагональ. Развивайте фигуры и рокируйте перед тем, как усилить давление на центр." },
  },
  'reti': {
    ro: { name: "Deschiderea Réti", idea: "Albul folosește calul și pionul c pentru a contesta centrul, apoi dezvoltă nebunul pe diagonala lungă." },
    ru: { name: "Дебют Рети", idea: "Белые оспаривают центр конём и пешкой c, затем выводят слона на длинную диагональ." },
  },
  'petrov': {
    ro: { name: "Apărarea Petrov", idea: "Negrul dezvoltă calul și atacă e4. După schimbul pionilor centrali, ambele tabere pot dezvolta un nebun și face rocada." },
    ru: { name: "Русская партия", idea: "Чёрные развивают коня с нападением на e4. После размена центральных пешек обе стороны могут вывести слона и рокировать." },
  },
  'philidor': {
    ro: { name: "Apărarea Philidor", idea: "Negrul susține e5 cu pionul d, dezvoltă ambii cai și face rocada. Albul poate câștiga spațiu cu d4." },
    ru: { name: "Защита Филидора", idea: "Чёрные защищают e5 пешкой d, развивают обоих коней и рокируют. Белые могут захватить пространство ходом d4." },
  },
  'bishops-opening': {
    ro: { name: "Deschiderea nebunului", idea: "Albul dezvoltă devreme nebunul și îl îndreaptă spre f7. Susține e4 cu d3, dezvoltă calul și fă rocada." },
    ru: { name: "Дебют слона", idea: "Белые рано выводят слона с прицелом на f7. Поддержите e4 ходом d3, выведите коня и рокируйте." },
  },
  'four-knights': {
    ro: { name: "Partida celor patru cai · Varianta spaniolă", idea: "Ambele tabere dezvoltă cei doi cai și fac rocada. Nebunul alb pune presiune pe calul care apără e5." },
    ru: { name: "Дебют четырёх коней · Испанский вариант", idea: "Обе стороны развивают обоих коней и рокируют. Белый слон давит на коня, защищающего e5." },
  },
  'two-knights-defense': {
    ro: { name: "Partida italiană · Apărarea celor doi cai", idea: "Negrul dezvoltă calul și atacă e4. Albul poate apăra pionul cu d3, apoi ambele tabere pot face rocada." },
    ru: { name: "Итальянская партия · Защита двух коней", idea: "Чёрные развивают коня и атакуют e4. Белые могут защитить пешку ходом d3, после чего обе стороны могут рокировать." },
  },
  'qga': {
    ro: { name: "Gambitul damei acceptat", idea: "Negrul ia pionul c și își dezvoltă piesele. Când Albul recuperează pionul cu nebunul, Negrul poate ataca d4 cu c5." },
    ru: { name: "Принятый ферзевый гамбит", idea: "Чёрные берут пешку c и развивают фигуры. Когда белые возвращают пешку слоном, чёрные могут атаковать d4 ходом c5." },
  },
  'tarrasch': {
    ro: { name: "Gambitul damei refuzat · Apărarea Tarrasch", idea: "Negrul atacă devreme d4 prin c5. După schimb, dezvoltă piesele în jurul pionului d izolat și folosește liniile deschise." },
    ru: { name: "Отказанный ферзевый гамбит · Защита Тарраша", idea: "Чёрные рано атакуют d4 ходом c5. После размена развивайте фигуры вокруг изолированной пешки d и используйте открытые линии." },
  },
  'modern-benoni': {
    ro: { name: "Apărarea Benoni modernă", idea: "Albul câștigă spațiu în centru cu d5. Negrul dezvoltă nebunul pe g7 și poate pregăti b5 pe flancul damei." },
    ru: { name: "Современная защита Бенони", idea: "Белые захватывают пространство в центре ходом d5. Чёрные выводят слона на g7 и могут подготовить b5 на ферзевом фланге." },
  },
  'english-symmetrical': {
    ro: { name: "Deschiderea engleză · Varianta simetrică", idea: "Negrul răspunde simetric. Ambele tabere își pot dezvolta nebunii pe diagonalele lungi și pot face rocada înainte de a deschide centrul." },
    ru: { name: "Английское начало · Симметричный вариант", idea: "Чёрные отвечают симметрично. Обе стороны могут вывести слонов на длинные диагонали и рокировать перед вскрытием центра." },
  },
  'nimzo-larsen': {
    ro: { name: "Atacul Nimzo–Larsen", idea: "Albul dezvoltă nebunul pe b2 pentru a pune presiune pe e5 de la distanță. Dezvoltă celelalte piese și fă rocada înainte de a ataca centrul." },
    ru: { name: "Дебют Ларсена", idea: "Белые выводят слона на b2, чтобы издалека давить на e5. Развивайте остальные фигуры и рокируйте перед борьбой за центр." },
  },
  'bird': {
    ro: { name: "Deschiderea Bird", idea: "Pionul f controlează e5, dar lasă regele mai expus. Dezvoltă calul și nebunul și fă rocada devreme." },
    ru: { name: "Дебют Бёрда", idea: "Пешка f контролирует e5, но её ход ослабляет позицию короля. Развивайте коня и слона и рокируйте вовремя." },
  },
  'sicilian-accelerated-dragon': {
    ro: { name: "Apărarea siciliană · Dragonul accelerat", idea: "Negrul dezvoltă nebunul pe g7 fără să joace mai întâi d6. Pionul alb de pe c4 îngreunează un avans rapid d5." },
    ru: { name: "Сицилианская защита · Ускоренный дракон", idea: "Чёрные выводят слона на g7 без предварительного d6. Белая пешка c4 затрудняет быстрое продвижение d5." },
  },
}

export function localizeOpening<T extends OpeningCopy & { id: string }>(line: T, language: Language): T {
  const translation = language === 'en' ? undefined : openingTranslations[line.id]?.[language]
  return translation ? { ...line, ...translation } : line
}
