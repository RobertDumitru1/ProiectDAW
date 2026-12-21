// Datele inițiale pentru modul demo. Persoanele și conturile sunt inventate.

export const DEMO_PASSWORD = 'parola123'

export const DEMO_ACCOUNTS = [
  { email: 'ana@demo.ro', label: 'Ana, studentă' },
  { email: 'mihai@demo.ro', label: 'Mihai, profil privat' },
  { email: 'admin@demo.ro', label: 'Administrator' },
]

const HOUR = 3600
const DAY = 24 * HOUR

// Un portret simplu, desenat, în locul unei fotografii reale.
function portrait(background, hair, skin, shirt, long) {
  const back = long ? `<path d="M22 44q-4-28 18-28t18 28v14H22z" fill="${hair}"/>` : ''
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 80">
<rect width="80" height="80" fill="${background}"/>${back}
<path d="M12 80q0-22 28-22t28 22z" fill="${shirt}"/>
<rect x="34" y="46" width="12" height="16" rx="6" fill="${skin}"/>
<ellipse cx="40" cy="38" rx="13" ry="15" fill="${skin}"/>
<path d="M26 37q0-18 14-18t14 18q-5-8-14-9-9 1-14 9z" fill="${hair}"/></svg>`
  return 'data:image/svg+xml,' + encodeURIComponent(svg)
}

export function createSeed() {
  const now = Math.floor(Date.now() / 1000)

  const student = (id, email, full_name, bio, faculty, study_year, visibility, avatar_url) => ({
    id, email, password: DEMO_PASSWORD, role: 'student', full_name, bio, faculty,
    study_year, visibility, avatar_url, created_at: now - (60 - id) * DAY,
  })

  const post = (id, author_id, age, kind, subject, title, content) => ({
    id, author_id, kind, subject, title, content, created_at: now - age,
  })

  return {
    lastId: 1000,
    users: [
      {
        id: 1, email: 'admin@demo.ro', password: DEMO_PASSWORD, role: 'admin',
        full_name: 'Administrator', bio: '', faculty: '', study_year: null,
        visibility: 'private', avatar_url: '', created_at: now - 60 * DAY,
      },
      student(2, 'ana@demo.ro', 'Ana Popescu',
        'Îmi fac rezumate la tot și le împart cu cine are nevoie.',
        'Matematică și Informatică', 3, 'public',
        portrait('#ffe873', '#5b3420', '#f0c5a0', '#1d4fb8', true)),
      student(3, 'mihai@demo.ro', 'Mihai Ionescu',
        'Pregătesc olimpiade studențești la algoritmică.',
        'Matematică și Informatică', 4, 'private',
        portrait('#bfe3ff', '#20242e', '#e2b088', '#d8334a', false)),
      student(4, 'stefan@demo.ro', 'Ștefan Munteanu',
        'Sisteme de operare și rețele. Întreabă-mă orice despre procese.',
        'Automatică și Calculatoare', 3, 'public',
        portrait('#c4f0b4', '#a8672c', '#f3cfae', '#1a2138', false)),
      student(5, 'ioana@demo.ro', 'Ioana Rădulescu',
        'Statistică aplicată, exemple cu numere, nu doar formule.',
        'Matematică și Informatică', 2, 'public',
        portrait('#ffc6dd', '#2b1a14', '#d9a37c', '#3f8f4f', true)),
      student(6, 'vlad@demo.ro', 'Vlad Țurcanu',
        'Baze de date și backend în Go.',
        'Cibernetică și Statistică', 3, 'public',
        portrait('#ffd9b0', '#3a2a20', '#edbf98', '#5a4bb0', false)),
      student(7, 'stefania@demo.ro', 'Ștefania Dobre',
        'Caut colegi pentru sesiunea de analiză.',
        'Matematică și Informatică', 1, 'private',
        portrait('#d9d2ff', '#b0522d', '#f5d3b8', '#d8334a', true)),
      student(8, 'radu@demo.ro', 'Radu Stancu',
        'Învăț mai bine când explic altora.',
        'Automatică și Calculatoare', 2, 'public',
        portrait('#bff0ea', '#6b6f7a', '#e8b993', '#1d4fb8', false)),
    ],
    follows: [
      { from: 2, to: 4, status: 'accepted', created_at: now - 20 * DAY },
      { from: 2, to: 5, status: 'accepted', created_at: now - 18 * DAY },
      { from: 2, to: 6, status: 'accepted', created_at: now - 9 * DAY },
      { from: 4, to: 2, status: 'accepted', created_at: now - 15 * DAY },
      { from: 5, to: 2, status: 'accepted', created_at: now - 12 * DAY },
      { from: 8, to: 4, status: 'accepted', created_at: now - 10 * DAY },
      { from: 5, to: 3, status: 'pending', created_at: now - 2 * DAY },
      { from: 8, to: 3, status: 'pending', created_at: now - 1 * DAY },
      { from: 3, to: 4, status: 'accepted', created_at: now - 7 * DAY },
    ],
    posts: [
      post(101, 4, 2 * HOUR, 'rezumat', 'Sisteme de operare', 'Cele patru condiții pentru deadlock',
        'Un deadlock apare doar dacă toate patru sunt adevărate în același timp:\n\n1. Excludere mutuală: resursa este folosită de un singur proces.\n2. Hold and wait: procesul ține o resursă și așteaptă alta.\n3. Fără preempțiune: resursa nu poate fi luată cu forța.\n4. Așteptare circulară: P1 așteaptă după P2, P2 după P3, iar ultimul după P1.\n\nCa să previi un deadlock, e suficient să strici una dintre ele. Cel mai simplu este să ceri resursele mereu în aceeași ordine, ceea ce elimină așteptarea circulară.'),
      post(102, 5, 6 * HOUR, 'exercitiu', 'Probabilități și statistică', 'Bayes: ce înseamnă de fapt un test pozitiv',
        'O boală afectează 1% din populație. Testul o depistează în 99% din cazuri, dar dă rezultat pozitiv și la 5% dintre oamenii sănătoși. Care este probabilitatea ca o persoană cu test pozitiv să fie bolnavă?\n\nP(pozitiv) = 0,99 · 0,01 + 0,05 · 0,99 = 0,0099 + 0,0495 = 0,0594\n\nP(bolnav | pozitiv) = 0,0099 / 0,0594 ≈ 0,167\n\nDeci doar 16,7%. Boala este rară, așa că majoritatea rezultatelor pozitive vin de la oameni sănătoși.'),
      post(103, 6, 1 * DAY, 'explicatie', 'Baze de date', 'INNER JOIN sau LEFT JOIN?',
        'Întrebarea utilă este: ce fac cu rândurile fără pereche?\n\nINNER JOIN le elimină. Dacă un student nu are nicio notă, dispare din rezultat.\nLEFT JOIN le păstrează. Studentul apare, iar coloanele din tabela de note sunt NULL.\n\nGreșeala clasică: pui o condiție pe tabela din dreapta în WHERE și LEFT JOIN se comportă ca un INNER JOIN, pentru că NULL nu trece de condiție. Condiția trebuie mutată în ON.'),
      post(104, 2, 1 * DAY + 5 * HOUR, 'exercitiu', 'Analiză matematică', 'Integrare prin părți: ∫ x·eˣ dx',
        'Alegem u = x și dv = eˣ dx, deci du = dx și v = eˣ.\n\n∫ x·eˣ dx = x·eˣ − ∫ eˣ dx = x·eˣ − eˣ + C = (x − 1)·eˣ + C\n\nVerificare prin derivare: eˣ + (x − 1)·eˣ = x·eˣ.\n\nRegula de alegere: u trebuie să devină mai simplu prin derivare. Aici x devine 1.'),
      post(105, 4, 3 * DAY, 'explicatie', 'Sisteme de operare', 'De ce sunt goroutinele mai ieftine decât thread-urile',
        'Un thread al sistemului de operare are o stivă mare și trece prin kernel la fiecare schimbare de context. O goroutină pornește cu o stivă de câțiva KB, care crește la nevoie, iar planificarea o face runtime-ul Go, fără apel de sistem.\n\nDe aceea serverul net/http își permite să pornească o goroutină pentru fiecare cerere.'),
      post(106, 3, 4 * DAY, 'rezumat', 'Algoritmi și structuri de date', 'Când folosești Dijkstra, BFS sau Bellman-Ford',
        'BFS: toate muchiile au același cost. O(V + E).\n\nDijkstra: costuri diferite, dar nenegative. O((V + E) log V) cu heap binar.\n\nBellman-Ford: pot exista costuri negative. O(V · E). Detectează și ciclurile de cost negativ.\n\nDacă graful este aciclic, nu ai nevoie de niciunul: sortare topologică și o singură trecere, O(V + E).'),
      post(107, 2, 6 * DAY, 'rezumat', 'Dezvoltarea aplicațiilor web în Go', 'Coduri de status, pe scurt',
        '200 citire reușită\n201 resursă creată, cu antetul Location\n204 reușit, fără corp\n400 cererea este greșită\n401 nu știm cine ești\n403 știm cine ești, dar nu ai voie\n404 resursa nu există\n409 cererea e corectă, dar intră în conflict cu datele existente\n\nDiferența dintre 401 și 403 cade des la examen.'),
      post(108, 8, 8 * DAY, 'explicatie', 'Rețele de calculatoare', 'Ce se întâmplă când scrii o adresă în browser',
        'Browserul află prin DNS adresa IP a domeniului, deschide o conexiune TCP, negociază TLS dacă adresa începe cu https, apoi trimite cererea HTTP. Abia după răspuns începe desenarea paginii, care pornește alte cereri pentru imagini, stiluri și scripturi.'),
    ],
    likes: [
      { post_id: 101, user_id: 2 }, { post_id: 101, user_id: 8 }, { post_id: 101, user_id: 3 },
      { post_id: 102, user_id: 4 }, { post_id: 102, user_id: 6 },
      { post_id: 103, user_id: 8 },
      { post_id: 104, user_id: 5 }, { post_id: 104, user_id: 4 },
      { post_id: 107, user_id: 5 },
    ],
    groups: [
      { id: 201, moderator_id: 2, name: 'Analiză pentru restanță', subject: 'Analiză matematică',
        description: 'Rezolvăm subiecte din anii trecuți, câte două pe săptămână. Fiecare aduce o rezolvare scrisă.',
        created_at: now - 14 * DAY },
      { id: 202, moderator_id: 4, name: 'Sisteme de operare, seria 34', subject: 'Sisteme de operare',
        description: 'Pregătim examenul din ianuarie: procese, sincronizare, memorie virtuală.',
        created_at: now - 10 * DAY },
      { id: 203, moderator_id: 6, name: 'Proiect Go: backend', subject: 'Dezvoltarea aplicațiilor web în Go',
        description: 'Ne ajutăm la proiectul de laborator: Gin, SQLite, sesiuni și Docker.',
        created_at: now - 4 * DAY },
    ],
    members: [
      { group_id: 201, user_id: 2, status: 'accepted' },
      { group_id: 201, user_id: 5, status: 'accepted' },
      { group_id: 201, user_id: 7, status: 'pending' },
      { group_id: 201, user_id: 8, status: 'pending' },
      { group_id: 202, user_id: 4, status: 'accepted' },
      { group_id: 202, user_id: 2, status: 'accepted' },
      { group_id: 202, user_id: 3, status: 'accepted' },
      { group_id: 203, user_id: 6, status: 'accepted' },
    ],
  }
}
