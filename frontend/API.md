# Contractul dintre frontend și backend

Toate rutele încep cu `/api`. Corpurile sunt JSON, cu excepția fotografiei. Un exemplu care rulează după aceste reguli este `src/mock/server.js`.

## Reguli generale

- **Sesiune:** cookie HttpOnly, setat la login. Frontendul nu îl citește; întreabă `GET /me`.
- **Erori:** mereu `{"error": "mesaj"}`. Frontendul afișează mesajul, deci trebuie scris pentru utilizator.
- **Timp:** `created_at` este în secunde Unix.
- **Liste paginate:** `?page=1` și răspunsul `{"items": [], "page": 1, "limit": 10, "total": 0}`. `items` este listă goală, nu `null`.
- **Orice rută protejată** răspunde cu 401 fără sesiune și cu 403 fără drepturi.

## Structuri

**UserBrief**, folosit în liste, la autor, la moderator și la membri:

```json
{ "id": 2, "full_name": "Ana Popescu", "bio": "...", "avatar_url": "/api/avatars/ab12.jpg" }
```

**User**, profilul văzut de altcineva:

```json
{
  "id": 2, "full_name": "Ana Popescu", "bio": "...", "avatar_url": "...",
  "visibility": "public",
  "relation": "none",
  "full": true,
  "faculty": "Matematică și Informatică",
  "study_year": 3,
  "followers_count": 2, "following_count": 3, "posts_count": 2,
  "groups": [{ "id": 201, "name": "...", "subject": "..." }]
}
```

- `relation`: `none`, `pending`, `accepted` sau `self`. Pentru vizitatori este `none`.
- `full`: `true` dacă cel care întreabă are voie să vadă profilul complet. Dacă este `false`, câmpurile de la `faculty` în jos **lipsesc din răspuns**.
- Emailul nu apare niciodată aici.

**Me**, utilizatorul curent:

```json
{
  "id": 2, "full_name": "...", "bio": "...", "avatar_url": "...",
  "email": "ana@demo.ro", "role": "student",
  "faculty": "...", "study_year": 3, "visibility": "public",
  "profile_complete": true, "pending_requests": 0
}
```

La un cont nou, textele sunt `""` și `study_year` este `null`. `pending_requests` este numărul cererilor de urmărire primite.

**Post:**

```json
{
  "id": 101, "kind": "rezumat", "title": "...", "subject": "...", "content": "...",
  "created_at": 1797890000, "author": { "...": "UserBrief" },
  "likes_count": 3, "liked_by_me": false
}
```

`kind`: `rezumat`, `exercitiu` sau `explicatie`.

**Group:**

```json
{
  "id": 201, "name": "...", "subject": "...", "description": "...",
  "created_at": 1797890000, "moderator": { "...": "UserBrief" },
  "members_count": 2, "my_status": "moderator"
}
```

`my_status`: `none`, `pending`, `accepted` sau `moderator`. `GET /groups/:id` adaugă `members`, o listă de UserBrief.

## Rute

Acces: **profil** înseamnă autentificat și cu profilul completat.

| Metodă și rută | Acces | Trimite | Primește |
| --- | --- | --- | --- |
| `GET /health` | oricine | | 200 |
| `POST /register` | oricine | `email`, `password` | 201 Me; 400; 409 email folosit |
| `POST /login` | oricine | `email`, `password` | 200 Me și cookie; 401 |
| `POST /logout` | autentificat | | 204 |
| `GET /me` | autentificat | | 200 Me; 401 |
| `PUT /me/profile` | autentificat | `email`, `full_name`, `bio`, `faculty`, `study_year` (număr), `visibility` | 200 Me; 400; 409 email folosit |
| `PUT /me/avatar` | autentificat | multipart, câmpul `avatar` | 200 Me; 413; 415 |
| `GET /users?q=&faculty=&study_year=&sort=&page=&limit=` | oricine | `sort`: `name` sau `newest` | 200 listă de User; 400 fără criteriu |
| `GET /users/:id` | oricine | | 200 User; 404 |
| `GET /users/:id/posts?q=&kind=&subject=&sort=&page=&limit=` | oricine | | 200 listă de Post; 403 profil privat |
| `POST /users/:id/follow` | profil | | 201 `{"status": "accepted"}` sau `"pending"`; 409 |
| `DELETE /users/:id/follow` | profil | | 204 |
| `GET /me/follow-requests` | profil | | 200 `{"items": [UserBrief]}` |
| `PUT /me/follow-requests/:id` | profil | `:id` este studentul care a cerut | 200 |
| `DELETE /me/follow-requests/:id` | profil | | 204 |
| `GET /feed?q=&kind=&subject=&sort=&page=&limit=` | profil | | 200 listă de Post |
| `GET /posts?q=&kind=&subject=&sort=&page=&limit=` | oricine | `sort`: `newest`, `oldest`, `updated`, `popular`, `title` | 200 listă de Post (doar profiluri publice) |
| `GET /subjects?limit=` | oricine | | 200 `{"items": [{"subject": "...", "posts_count": 2}]}` |
| `GET /posts/:id` | oricine | | 200 Post; 403; 404 |
| `POST /posts` | profil | `kind`, `title`, `subject`, `content` | 201 Post; 400 |
| `PUT /posts/:id` | autorul sau administratorul | la fel | 200 Post; 403 |
| `DELETE /posts/:id` | autorul sau administratorul | | 204; 403 |
| `PUT /posts/:id/like` | profil | | 204, și dacă like-ul există deja |
| `DELETE /posts/:id/like` | profil | | 204 |
| `GET /groups?q=&page=` | autentificat | | 200 listă de Group |
| `GET /groups/:id` | autentificat | | 200 Group cu `members`; 404 |
| `POST /groups` | profil | `name`, `subject`, `description` | 201 Group; 400 |
| `DELETE /groups/:id` | moderatorul sau administratorul | | 204; 403 |
| `POST /groups/:id/join` | profil | | 201; 409 |
| `DELETE /groups/:id/join` | profil | | 204; 409 pentru moderator |
| `GET /groups/:id/requests` | moderatorul | | 200 `{"items": [UserBrief]}` |
| `PUT /groups/:id/requests/:userId` | moderatorul | | 200 |
| `DELETE /groups/:id/requests/:userId` | moderatorul | | 204 |
| `DELETE /groups/:id/members/:userId` | moderatorul | | 204; 409 pentru moderator |
| `GET /admin/users?page=` | administratorul | | 200 listă de Me, plus `created_at` |
| `DELETE /admin/users/:id` | administratorul | | 204; 403 pentru administrator |

## Limite verificate și în interfață

| Câmp | Regulă |
| --- | --- |
| parolă | 8–72 de octeți |
| `full_name` | 3–100 de caractere |
| `bio` | 1–300 |
| `faculty`, `subject` | 2–100 |
| `study_year` | 1–6 |
| `title` | 3–150 |
| `content` | 1–10000 |
| numele grupului | 3–100 |
| descrierea grupului | 10–500 |
| fotografie | JPEG, PNG sau WebP, cel mult 2 MB |
