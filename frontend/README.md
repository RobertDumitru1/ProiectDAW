# StudyHub: frontend în React

## Pornire

Ai nevoie de Node.js 22.12 sau mai nou (`node -v`).

```
cd frontend
npm install
npm run dev
```

Deschide http://localhost:5173. Oprești serverul cu Ctrl+C.

## Comenzi

| Comandă | Ce face |
| --- | --- |
| `npm run dev` | pornește aplicația în modul demo, fără backend |
| `npm run dev:api` | pornește aplicația legată de backendul Go de pe portul 8080 |
| `npm test` | rulează testele automate |
| `npm run build` | creează varianta finală, în `dist/` |

La o modificare salvată, pagina din browser se actualizează singură.

## Modul demo

Un backend simulat (`src/mock/server.js`) răspunde în locul celui din Go, după regulile din `API.md`.
Datele sunt inventate și stau doar în browserul tău. „Resetează datele”, din bara galbenă, le readuce la început.

Conturi, toate cu parola `parola123`:

| Email | Ce poți verifica |
| --- | --- |
| `ana@demo.ro` | flux cu postări, moderator la un grup cu cereri în așteptare |
| `mihai@demo.ro` | profil privat, cu cereri de urmărire primite |
| `admin@demo.ro` | administrare |

## Legarea la backend

1. Backendul pornește pe portul 8080 și respectă `API.md`.
2. Pornește frontendul cu `npm run dev:api`.

Vite trimite cererile `/api` către `http://127.0.0.1:8080` (vezi `vite.config.js`), deci nu este nevoie de CORS în Go.
Codul paginilor nu se schimbă între cele două moduri.

## Structura

```
src/
├── main.jsx          pornirea aplicației
├── App.jsx           toate adresele și cine are acces la ele
├── styles.css        tot aspectul
├── api/              cererile către server, câte un fișier pe modul
├── context/          date globale: utilizatorul curent, mesajele scurte
├── hooks/            logică refolosită: încărcare, formulare, acțiuni
├── lib/              validare și formatare, funcții simple, testate
├── components/       bucăți de interfață refolosite
├── pages/            câte un fișier pentru fiecare ecran
└── mock/             backendul simulat și datele demo
tests/                testele automate
```

Drumul unei acțiuni: pagină → funcție din `api/` → `api/client.js` → server.
