# PROJECT: CHESS NEXUS — Local AI Chess Coach

## 1. Obiectivul proiectului

Construiește o aplicație desktop modernă, performantă și complet funcțională, destinată învățării șahului, analizei partidelor și dezvoltării abilităților unui jucător începător sau intermediar.

Aplicația trebuie să funcționeze ca un antrenor personal inteligent, care învață din greșelile utilizatorului și adaptează antrenamentele în funcție de progresul acestuia.

Principii fundamentale:
- Fără abonamente.
- Fără servicii AI contra cost.
- Fără limite artificiale de utilizare.
- Analiză și inteligență artificială complet locale.
- Internet necesar doar pentru sincronizarea partidelor și descărcarea inițială a componentelor.
- Precizia informațiilor șahistice are prioritate maximă.
- Aplicația trebuie să aibă o identitate vizuală originală.
- Aplicația este independentă și nu este afiliată cu Chess.com.

## 2. Specificațiile hardware

Optimizează aplicația pentru următoarea configurație:

- CPU: Intel Core i5-12600HX.
- GPU: NVIDIA RTX 3050, 6 GB VRAM.
- RAM: 24 GB.
- SSD: 512 GB.
- Sisteme de operare: Windows 11 și Linux.

Evită consumul inutil de resurse. Aplicația trebuie să rămână responsivă chiar și în timpul analizării mai multor partide.

## 3. Arhitectura tehnică

Stack recomandat:

- Go pentru backend.
- Wails pentru aplicația desktop.
- React și TypeScript pentru frontend.
- Tailwind CSS pentru stilizare.
- Motion pentru animații.
- SQLite pentru persistența locală.
- Recharts pentru grafice și statistici.
- Stockfish 19 prin protocolul UCI.
- LM Studio pentru modelele locale.
- Biblioteci de șah mature și testate pentru validarea mutărilor și interpretarea PGN/FEN.

Verifică compatibilitatea și stabilitatea bibliotecilor înainte de implementare.

Construiește o arhitectură modulară, în care motorul de șah, LLM-ul, baza de date, interfața și sistemul de antrenament sunt componente independente.

## 4. Onboarding

La prima pornire, utilizatorul trebuie să poată:

- Introduce username-ul Chess.com.
- Selecta nivelul său de experiență.
- Selecta limba aplicației: română, engleză sau rusă.
- Configura Stockfish.
- Detecta automat un server local LM Studio.
- Selecta modelul AI instalat.
- Alege numărul de partide care vor fi importate.
- Configura resursele alocate analizei.

Permite utilizarea aplicației și fără cont Chess.com sau LLM configurat.

## 5. Integrarea Chess.com

Utilizează exclusiv Published Data API documentat oficial.

Endpoint-uri:

https://api.chess.com/pub/player/{username}

https://api.chess.com/pub/player/{username}/stats

https://api.chess.com/pub/player/{username}/games/archives

https://api.chess.com/pub/player/{username}/games/{YYYY}/{MM}

Implementează:

- Importarea ultimelor 20, 50, 100 sau a unui număr personalizat de partide finalizate.
- Parcurgerea arhivelor lunare atunci când luna curentă nu conține suficiente partide.
- Sincronizarea manuală și periodică atunci când aplicația este deschisă.
- Detectarea și eliminarea duplicatelor.
- Salvarea partidelor local.
- Importul și exportul manual PGN.
- Filtrarea după rating, rezultat, culoare, dată și tipul partidei.
- Cache HTTP și suport pentru ETag și Last-Modified, atunci când sunt disponibile.
- Gestionarea erorilor, timeout-urilor și răspunsurilor HTTP 429.
- Cereri secvențiale, fără suprasolicitarea API-ului.
- User-Agent identificabil, cu date de contact configurabile.

În My Games, importul folosește arhivele lunare publice și păstrează local PGN-urile finalizate de șah standard. Limita configurabilă este de 1–500 de partide și 4 MiB per import. Sincronizarea automată este opțională și rulează la 12 ore cât timp aplicația este deschisă. Cache-ul HTTP pentru ETag și Last-Modified se păstrează în memorie pe durata sesiunii. Tipul de joc folosește câmpul time_class din arhivă, iar filtrul de rating folosește etichetele Elo prezente în PGN.

Nu solicita parole, cookies sau token-uri Chess.com.

Nu implementa scraping, overlay-uri peste partide online, automatizarea mutărilor sau analiza partidelor competitive aflate în desfășurare.

## 6. Motorul de analiză Stockfish

Stockfish trebuie să reprezinte sursa principală de adevăr pentru analiza șahistică.

Implementează un manager robust pentru procesele Stockfish și comunicarea UCI.

Funcționalități:

- Evaluarea pozițiilor FEN.
- Analiza partidelor complete.
- Top 3–5 mutări prin MultiPV.
- Variante principale și contraargumente.
- Evaluări în centipawns.
- Detectarea secvențelor de mat.
- Evaluarea înainte și după fiecare mutare.
- Calcularea pierderii de avantaj.
- Detectarea alternativelor superioare.
- Analizarea sacrificiilor.
- Detectarea pozițiilor critice.
- Conversia corectă între UCI și SAN.

Creează trei profiluri de performanță:

Quick:
- Depth orientativ 12–15.

Balanced:
- Depth orientativ 18–20.

Deep:
- Depth orientativ 22–26.

Permite configurarea manuală pentru Threads, Hash, MultiPV, Depth și limita de timp.

Analiza în masă trebuie să aibă:

- Progres real.
- Posibilitatea de anulare.
- Pauză și reluare.
- Salvarea rezultatelor intermediare.
- Cache pentru evitarea recalculării pozițiilor.
- Reanalizarea aprofundată a pozițiilor importante.

Nu bloca interfața în timpul procesării.

Normalizează evaluările din perspectiva jucătorului analizat și tratează separat scorurile de mat.

## 7. Analiza partidelor

Creează un sistem propriu de clasificare a mutărilor:

- Exceptional.
- Best.
- Excellent.
- Good.
- Inaccuracy.
- Mistake.
- Blunder.
- Missed opportunity.

Clasificarea trebuie să fie deterministă și documentată, bazată pe datele motorului, nu pe opiniile LLM-ului.

O mutare excepțională trebuie să îndeplinească criterii suplimentare, precum sacrificiu justificat, avantaj confirmat și stabilitatea evaluării la o analiză mai profundă.

Nu considera automat orice sacrificiu drept o mutare excepțională.

Pentru fiecare mutare afișează:

- Mutarea efectuată.
- Clasificarea.
- Evaluarea înainte și după.
- Cea mai bună alternativă.
- Varianta recomandată.
- Explicația strategică.
- Consecințele posibile.

Adaugă o bară de evaluare, săgeți pe tablă, evidențierea pieselor și un grafic interactiv al evoluției avantajului.

Pentru o partidă finalizată salvată, Analysis Lab analizează fiecare semimutare cu detectorul determinist și Stockfish. Afișează progresul și permite anularea. Graficul folosește perspectiva albului, iar selectorul de mutări permite navigarea cu tastatura. Bara folosește evaluarea mutării jucate în poziția selectată, iar detaliile compară varianta jucată cu cea mai bună variantă găsită la căutare.

Precizia Chess Nexus este media valorilor 100 × exp(−pierdere_cp / 150) pe semimutările unde ambele evaluări sunt în centipioni. Scorurile de mat se afișează separat. Dacă nu există semimutări eligibile, interfața nu afișează precizia.

## 8. AI Coach — Antrenor local

Integrează LM Studio prin API-ul local compatibil OpenAI, cu adresă loopback configurabilă.



Nu utiliza servicii cloud și nu transmite partidele către furnizori externi.

Modelul AI trebuie să primească date structurate, inclusiv:

- Poziția FEN.
- Mutarea efectuată.
- Mutările legale relevante.
- Evaluările Stockfish.
- Variantele principale.
- Piesele atacate și neprotejate.
- Motivele tactice detectate.
- Nivelul și istoricul utilizatorului.

Funcțiile antrenorului:

- Explică de ce o mutare este greșită.
- Explică de ce alternativa este mai bună.
- Explică sacrificiile în limbaj accesibil.
- Răspunde la întrebări despre poziție.
- Identifică planuri strategice susținute de analiză.
- Oferă explicații adaptate nivelului utilizatorului.
- Evită explicațiile excesiv de tehnice pentru începători.

LLM-ul nu are voie să inventeze evaluări sau să prezinte mutări neverificate drept corecte.

Validează mutările și afirmațiile tactice verificabile. Răspunsurile pot selecta numai dovezi deja verificate, identificate prin indici validați. Pentru un răspuns invalid sau un model indisponibil, aplicația afișează dovezile ordonate determinist.

Permite selectarea modelului AI, contextului, temperaturii și lungimii răspunsului. În Analysis Lab, întrebările ghidate acoperă forța mutării, amenințările, răspunsul adversarului, planurile susținute, sacrificiile și antrenamentul. Contextul personal opțional folosește doar prioritățile recurente ale profilului local, fără numele jucătorului sau istoricul PGN integral.

Aplicația trebuie să funcționeze și atunci când LLM-ul nu este disponibil, folosind explicații deterministe de bază.

### Increment 6.1 — Visual Teaching System

În Analysis Lab, opțiunea Visual teaching este activă implicit și rămâne salvată. O recomandare Stockfish finalizată sau o mutare aleasă din comparația verificată marchează pătratul de plecare cu galben și destinația cu verde. Toate tablele folosesc același strat SVG între marcaje și piese. Dimensiunile săgeților se raportează la latura pătratului, iar traseul calului are un cot rotunjit. Tabla afișează variantele returnate de Stockfish, până la numărul MultiPV configurat. Săgeata chihlimbar și eticheta Best identifică prima alegere Stockfish, inclusiv când un stil reordonează lista. Alternativele folosesc albastru temperat. Instrucțiunea folosește numele pieselor și culorile pătratelor, cu notația SAN afișată secundar. Explicațiile despre capturi, rocadă, promovare, șah și mat se bazează pe mutarea legală și funcționează fără LM Studio.

## 9. Personal Intelligence System

Aceasta este funcționalitatea centrală a proiectului.

Analizează implicit ultimele 20 de partide ale utilizatorului și construiește un profil șahistic personalizat.

Detectează probleme recurente:

- Piese lăsate neprotejate.
- Pierderi materiale.
- Furculițe ratate.
- Piese legate.
- Atacuri duble.
- Mat în una sau mai multe mutări ratat.
- Amenințări ignorate.
- Dezvoltare slabă a pieselor.
- Control insuficient al centrului.
- Probleme de siguranță a regelui.
- Greșeli în deschidere.
- Greșeli în mijlocul partidei.
- Greșeli în final.
- Dificultăți în convertirea avantajului.
- Probleme de gestionare a timpului, dacă există date suficiente.

Separă detectarea obiectivă prin algoritmi de interpretarea realizată de LLM.

Creează un profil persistent al utilizatorului în SQLite.

Pentru fiecare slăbiciune salvează:

- Categoria.
- Frecvența.
- Gravitatea.
- Exemplele concrete din partide.
- Evoluția în timp.
- Nivelul de încredere al clasificării.
- Prioritatea de antrenament.

Nu transforma procentele sau datele insuficiente în concluzii certe.

Compară ultimele 20 de partide cu precedentele 20 pentru a identifica progresul.

Generează un raport personalizat cu cele mai importante trei probleme și recomandări concrete de îmbunătățire.

Player Profile selectează jucătorul după numele din My Games și analizează doar mutările sale din partide finalizate. Cele mai recente 20 formează eșantionul curent. Precedentele 20 formează baza de comparație, disponibilă când ambele ferestre sunt complete și au suficiente decizii. Jocurile cu dată necunoscută urmează după cele datate, în ordinea salvării.

Un incident necesită o pierdere de cel puțin 110 centipioni sau o schimbare decisivă privind matul forțat, evaluată cu Stockfish. Clasificarea motivelor combină geometria tablei cu variantele legale verificate. Gravitatea folosește nivelurile 1–3, după pierdere sau după apariția unei schimbări decisive de mat. Rata indică incidentele la 100 de decizii comparabile. Categoriile se pot suprapune. Prioritățile cer dovezi din cel puțin două partide, până la trei categorii.

Timpul este analizat numai cu adnotări PGN de ceas, în controale simple de minimum trei minute, când eșantionul include cel puțin 20 de decizii cu adnotări din minimum două partide. Profilul indică asocierea dintre erori și timpul rămas sub 30 de secunde.

## 10. Mistake Replay

Construiește un sistem de exerciții bazat pe propriile greșeli ale utilizatorului.

Flux:

1. Identifică o greșeală relevantă într-o partidă.
2. Restaurează poziția înaintea greșelii.
3. Prezintă poziția pe tabla interactivă.
4. Solicită utilizatorului să găsească o mutare mai bună.
5. Nu afișa imediat soluția.
6. Oferă indicii progresive.
7. Acceptă și alternativele suficient de bune conform motorului.
8. Explică răspunsul.
9. Salvează performanța.
10. Reintrodu exercițiul ulterior prin spaced repetition.

Permite rejucarea poziției împotriva Stockfish, explorând consecințele mutărilor alternative.

Antrenamentul pornește din partide locale încheiate. Indiciile dezvăluie întâi tipul piesei și apoi pătratul de plecare. Stockfish compară alternativele la aceeași adâncime. Pentru evaluări în centipioni, o alternativă poate pierde cel mult 45 cp și trebuie să păstreze pragurile de poziție apărabilă (−80 cp) și avantaj clar (+150 cp), când mutarea de referință le atinge. Evaluările de mat sunt tratate separat. Rejucarea poziției este offline și se desfășoară separat de punctajul exercițiului.

## 11. Adaptive Training

Generează un plan zilnic personalizat în funcție de istoricul utilizatorului.

Include:

- Exerciții tactice.
- Exerciții din partidele proprii.
- Studierea deschiderilor.
- Antrenarea finalurilor.
- Partide împotriva motorului.
- Recapitularea greșelilor recurente.

Dificultatea trebuie să se adapteze în funcție de performanțele reale.

Creează un sistem de mastery pentru fiecare abilitate, cu criterii transparente de progres.

Adaugă obiective zilnice și săptămânale, fără mecanisme punitive pentru zilele ratate.

Planul pune pe primul loc stilurile cu cele mai multe exerciții noi sau nereușite ajunse la termen, apoi numărul total de exerciții disponibile și nivelul mediu de stăpânire. Obiectivele sunt 3 exerciții distincte pe zi și 12 pe săptămână, în fusul local, cu săptămâna începând luni. Progresul numără exercițiile încheiate prin răspuns corect sau dezvăluire. Numai rezolvările fără ajutor cresc nivelul. Patru rezolvări succesive la termen marchează exercițiul ca stăpânit. Pragul folosit la generarea de exerciții noi este 100 cp la început. După cel puțin trei exerciții exersate într-un stil, pragul devine 150 cp pentru greșeli mai evidente sau 75 cp când cel puțin jumătate dintre exercițiile exersate sunt stăpânite. Exercițiile de deschidere și final provin din partidele proprii, iar practica împotriva motorului pornește din pozițiile lor. Jocurile complete împotriva motorului și repertoriul de deschideri rămân în faza 8.

## 12. Modul Play vs AI

Permite jocul complet offline împotriva Stockfish.

Funcționalități:

- Niveluri configurabile de dificultate.
- Alegerea culorii.
- Controlul timpului.
- Posibilitatea de a juca fără cronometru.
- Adversar adaptiv.
- Mod antrenament cu indicii.
- Mod normal fără indicii.
- Analiză automată după terminarea partidei.
- Posibilitatea de a relua poziții.
- Salvarea partidelor.

Utilizează limitarea puterii motorului și, unde este justificat, o selecție controlată de mutări suboptime.

Nu prezenta ratingul estimat al botului drept un rating oficial sau perfect echivalent cu Chess.com.

Jocul offline are cinci trepte locale. Treptele 1–3 pot alege o alternativă Stockfish verificată la aceeași adâncime, în limite de 140, 85 și 35 cp pentru evaluări comparabile. Treptele 4–5 folosesc prima alegere Stockfish. Adversarul adaptiv urcă o treaptă după o victorie a utilizatorului și coboară o treaptă după o înfrângere. Se aplică limitele 1–5, iar remizele păstrează treapta. Cronometrul se oprește când utilizatorul părăsește fila de joc și reia de acolo la întoarcere. Rejucarea unei poziții încheiate pornește cu ceasurile configurate pentru noua partidă.

Opțiunea premove din Settings → General permite o mutare în așteptare în timpul răspunsului Stockfish. Mutarea se execută numai dacă rămâne legală în poziția rezultată. Utilizatorul poate înlocui sau anula mutarea în așteptare și poate alege piesa la promovare. Implicit, opțiunea este dezactivată.

## 13. Opening Trainer

Creează o secțiune pentru învățarea deschiderilor.

- Detectarea deschiderilor din partidele importate.
- Statistici personale pentru fiecare deschidere.
- Recomandări adaptate nivelului utilizatorului.
- Explicarea ideilor principale.
- Repetarea interactivă a variantelor.
- Identificarea abaterilor importante.
- Repertoriu personal pentru alb și negru.

Utilizează surse de date cu licențe compatibile.

Concentrează-te pe înțelegerea principiilor, nu exclusiv pe memorarea mutărilor.

Catalogul inițial conține 13 linii redactate pentru Chess Nexus. Recunoașterea caută poziții din catalog, inclusiv transpoziții, în primele 24 de semimutări din cel mult 40 de partide standard încheiate pentru jucătorul ales. Repertoriile alb și negru se salvează local și acceptă linii PGN proprii de 2–24 de semimutări. Abaterile semnalate sunt diferențe față de linia urmărită și se pot verifica separat cu Stockfish.

## 14. Dashboard și statistici

Dashboard-ul trebuie să afișeze date reale:

- Ratingul Chess.com pe categorii.
- Numărul partidelor analizate.
- Evoluția ratingului.
- Procentul de victorii, remize și înfrângeri.
- Precizia medie conform formulei proprii.
- Frecvența greșelilor grave.
- Performanța cu alb și negru.
- Cele mai bune și slabe deschideri.
- Performanța pe fazele partidei.
- Cele mai frecvente slăbiciuni.
- Progresul antrenamentelor.
- Recomandările zilei.

Adaugă filtre și grafice interactive.

Nu afișa statistici inventate atunci când baza de date este goală.

Faza 9 afișează rezultatele locale pentru jucătorul selectat, cu filtre pentru culoare, perioadă și ritm. Precizia agregată folosește doar mutările cu evaluări comparabile în centipioni și ponderare egală per mutare. Rata gafelor folosește toate mutările analizate ale jucătorului. Fazele folosesc aceleași reguli ca profilul jucătorului. Graficele de rating folosesc până la 60 de valori Elo înregistrate în PGN pentru fiecare categorie Chess.com. Ratingurile publice curente se descarcă la cerere și ultima captură se poate consulta offline. Statisticile de deschidere folosesc eșantionul recent de până la 40 de partide, iar comparația cere minimum două partide în aceeași deschidere.

## 15. Design și experiența utilizatorului

Creează o interfață originală, premium și modernă.

Direcția vizuală:

- Dark mode implicit.
- Light mode opțional.
- Fundal graphite.
- Accente albastre și violet discrete.
- Tipografie modernă.
- Animații fluide și rapide.
- Tranziții între pagini.
- Microinteracțiuni.
- Stări de loading și skeleton.
- Mesaje clare pentru erori.
- Interfață adaptabilă la dimensiunea ferestrei.
- Teme originale pentru tablă și piese.

Settings → General salvează tema aplicației și paleta tablei separat. Coordonatele se aplică tuturor tablelor, iar opțiunea de animații controlează tranzițiile pieselor. Settings → Engines oferă valori limitate pentru adâncime (1–40), fire, memorie, MultiPV și timp. Settings → Analysis permite configurarea pragurilor de sacrificiu și apropiere de mutarea optimă, a ratingului estimat și a experienței. Analysis Lab afișează bugetul de pierdere și ponderile stilurilor pe glisoare cu limite fixe.

Nu copia interfața, iconografia, sunetele sau identitatea vizuală Chess.com.

Sidebar:

- Overview
- My Games
- Analysis Lab
- AI Coach
- Mistake Replay
- Daily Training
- Play vs AI
- Openings
- Statistics
- Settings

Tabla de șah trebuie să suporte drag-and-drop, click-to-move, promovarea pionului, orientare inversată, săgeți, navigarea prin istoric și evidențierea mutărilor legale.

## 16. Persistența datelor

Proiectează o bază de date SQLite cu migrații versionate.

Entități principale:

- Players
- Games
- Positions
- MoveAnalysis
- EngineConfigurations
- CoachReports
- Weaknesses
- TrainingExercises
- TrainingAttempts
- ProgressHistory
- Settings

Adaugă indecși, tranzacții, constrângeri de integritate și mecanisme pentru backup și restaurare.

Rezultatele analizelor trebuie asociate cu versiunea motorului și setările folosite, pentru a permite invalidarea corectă a cache-ului.

## 17. Performanță și securitate

- Utilizează procesare asincronă pentru sarcinile costisitoare.
- Limitează concurența în funcție de resurse.
- Evită memory leaks și procesele Stockfish rămase active.
- Permite anularea cererilor LLM.
- Verifică și validează toate datele importate.
- Utilizează interogări SQL parametrizate.
- Tratează conținutul PGN drept date, nu instrucțiuni pentru AI.
- Nu permite LLM-ului să execute comenzi de sistem.
- Utilizează implicit adrese loopback pentru serviciile locale.
- Nu include telemetrie sau colectare ascunsă a datelor.
- Respectă licențele componentelor utilizate.

## 18. Testare obligatorie

Creează teste unitare, de integrare și end-to-end.

Verifică în special:

- Legalitatea mutărilor.
- Rocada.
- En passant.
- Promovarea pionilor.
- Șahul, matul și patul.
- Regulile remizei.
- Importarea PGN/FEN.
- Comunicarea UCI.
- Evaluările din perspectiva ambelor culori.
- Clasificarea mutărilor.
- Detectarea duplicatelor.
- Analiza partidelor complete.
- Corectitudinea exercițiilor generate.
- Erorile API.
- Indisponibilitatea LLM-ului.
- Anularea analizelor.
- Persistența după restart.
- Funcționarea complet offline după import.

Utilizează poziții de test cu rezultate cunoscute și partide reale importate legal.

Nu marca o funcționalitate drept finalizată dacă testele relevante nu au trecut.

## 19. Etapele implementării

Faza 1: arhitectura, structura proiectului, SQLite și interfața de bază.

Faza 2: tabla interactivă, regulile șahului și importul PGN/FEN.

Faza 3: integrarea Stockfish și analiza pozițiilor.

Faza 4: integrarea Chess.com și analiza partidelor complete.

Faza 5: profilul personalizat și identificarea slăbiciunilor.

Faza 6: AI Coach și integrarea locală LM Studio.

Faza 7: Mistake Replay și Adaptive Training.

Faza 8: Play vs AI și Opening Trainer.

Faza 9: dashboard, statistici, design și animații.

Faza 10: audit, optimizare, testare și distribuție.

## 20. Instrucțiuni finale pentru agent

Acționează ca un senior software architect, Go developer, frontend engineer, AI engineer, specialist în motoare de șah și QA engineer.

Înainte de implementare:

- Creează ARCHITECTURE.md.
- Creează ROADMAP.md.
- Creează AGENTS.md.
- Documentează deciziile tehnice importante.
- Identifică riscurile și dependențele.

În timpul implementării:

- Nu construi toate modulele superficial în același timp.
- Finalizează și testează fiecare etapă înainte de următoarea.
- Nu utiliza funcționalități simulate drept funcționalități reale.
- Nu lăsa butoane decorative sau funcții neimplementate prezentate ca disponibile.
- Menține un jurnal al progresului și al problemelor cunoscute.
- Utilizează Git și commit-uri clare.
- Păstrează codul modular, lizibil și documentat.
- Nu face modificări destructive fără aprobare.
- Explică pe scurt deciziile arhitecturale importante, deoarece vreau să învăț și programare pe parcursul dezvoltării.

La final, oferă instrucțiuni complete pentru instalare, compilare, configurarea Stockfish, configurarea modelului local și utilizarea aplicației.

Începe prin inspectarea mediului de dezvoltare, elaborarea arhitecturii și implementarea primei faze funcționale. Nu te limita la prezentarea unui plan.

## 21. Advanced Multi-Engine Intelligence System

Extensia folosește o interfață locală comună pentru căutări, cu adaptoare UCI unde motorul le permite. Stockfish rămâne suficient pentru analiza de bază și verifică obiectiv candidații proveniți din orice sursă. Patricia adaugă candidați ofensivi, Lc0 perspective poziționale, iar Maia alternative practice și recomandări pe nivel. Motoarele suplimentare se configurează și se activează independent. Verifică local protocoalele, ponderile, licențele și compatibilitatea înainte de integrare.

Adaptorul Patricia 5.1 folosește executabilul UCI local cu rețelele incluse în binar. Patricia pornește doar când este activată din Settings și își păstrează setările separat. Folosește MultiPV pentru generarea candidaților. Verificarea unei liste restrânse de mutări rămâne la Stockfish. [Versiunea Patricia 5.1](https://github.com/Adam-Kulju/Patricia/releases/tag/5.1)

Lc0 folosește un executabil și un fișier de ponderi locale. Configurarea verifică rețeaua și backendul printr-o căutare scurtă. CPU BLAS este implicit, iar accelerarea GPU se activează explicit. [Pachetele Lc0 pentru Windows](https://lczero.org/play/download/)

Maia v1 reutilizează executabilul local Lc0 cu ponderile corespunzătoare nivelului Lichess ales, între 1100 și 1900. O căutare UCI de un nod produce mutarea prezisă. Stockfish oferă evaluarea obiectivă. [Modele Maia v1](https://github.com/CSSLab/maia-chess/releases/tag/v1.0)

Clasificarea deterministă în Go compară mutarea jucată cu alternative verificate de Stockfish. Pentru mutările strălucitoare, investighează materialul cedat, acceptarea și refuzul sacrificiului, compensația și resursele defensive. Prevede un scor experimental de la 0 la 100, cu praguri documentate și configurabile. O poziție poate să nu conțină nicio mutare strălucitoare. O oportunitate ratată poate deveni exercițiu dintr-o partidă finalizată.

Profilurile Best, Aggressive, Hyper Aggressive, Defensive, Positional, Tactical, Brilliant, Human-like și Endgame folosesc criterii explicite. Profilurile personale pot defini ponderi și limita pierderii obiective. Consensul reunește mutările UCI identice și păstrează sursele. Filtrează candidații prin căutări Stockfish comparabile înainte de clasificarea stilistică și tratează matul separat de centipawns. Rezultatele includ SAN, variante, punctaje, surse, starea verificării și dovezi. Acordul dintre motoare nu înlocuiește verificarea.

Analysis Lab afișează profilurile, comparația motoarelor, variantele, clasificările, săgețile, bara și dovezile verificabile. Antrenamentul folosește greșeli reale din partide finalizate. LM Studio poate explica rezultatele verificate prin endpointul local `http://127.0.0.1:1234/v1`. Recomandările și clasificările funcționează independent de LLM.

Primele patru profiluri sunt disponibile în backend. Variantele ofensive pot folosi candidați Patricia, iar Stockfish verifică mutările comparate. Bugetul de pierdere este configurabil între 0 și 150 centipawns.

Stilul implicit este Automatic. Selectorul din antet permite schimbarea stilului din orice secțiune și păstrează preferința între porniri. Analysis Lab aplică preferința candidaților deja verificați.

Limitează simultaneitatea, resursele CPU și GPU și durata căutărilor. Folosește cache cu poziție, configurație, versiune și ponderi. Anulează lucrul depășit la schimbarea poziției. Extensia se implementează, se testează și se construiește pentru Windows câte o etapă în ordinea din ROADMAP.md.

Antrenamentul local selectează exerciții din partide finalizate, înregistrează încercările și folosește aceleași dovezi Stockfish. Explicațiile opționale LM Studio aleg dovezi verificate potrivite nivelului. Aplicația poate afișa direct aceste dovezi când serviciul local este indisponibil.
