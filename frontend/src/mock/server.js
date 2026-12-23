import { createSeed } from './seed'

const DB_KEY = 'studyhub-demo-db'
const SESSION_KEY = 'studyhub-demo-session'
const LIMIT = 10
const MAX_AVATAR = 2 * 1024 * 1024

let db = read(DB_KEY) ?? createSeed()
let sessionUserId = read(SESSION_KEY) ?? null

function read(key) {
  try {
    return JSON.parse(localStorage.getItem(key))
  } catch {
    return null
  }
}

function save() {
  try {
    localStorage.setItem(DB_KEY, JSON.stringify(db))
    localStorage.setItem(SESSION_KEY, JSON.stringify(sessionUserId))
  } catch {
  }
}

export function resetMock() {
  db = createSeed()
  sessionUserId = null
  save()
}

class HttpError extends Error {
  constructor(status, message) {
    super(message)
    this.status = status
  }
}

const fail = (status, message) => {
  throw new HttpError(status, message)
}

const now = () => Math.floor(Date.now() / 1000)
const nextId = () => ++db.lastId
const byNewest = (a, b) => b.created_at - a.created_at || b.id - a.id

const normalize = (text) =>
  text.toLowerCase().normalize('NFD').replace(/\p{Diacritic}/gu, '').trim()

function paginate(items, params) {
  const page = Number(params.get('page') ?? 1)
  if (!Number.isInteger(page) || page < 1) fail(400, 'pagină invalidă')
  const limit = Number(params.get('limit') ?? LIMIT)
  if (!Number.isInteger(limit) || limit < 1 || limit > 50) fail(400, 'limită invalidă')
  return {
    items: items.slice((page - 1) * limit, page * limit),
    page,
    limit,
    total: items.length,
  }
}

function text(body, field, label, min, max) {
  const value = String(body?.[field] ?? '').trim()
  if (value.length < min) fail(400, `${label}: minimum ${min} caractere`)
  if (value.length > max) fail(400, `${label}: maximum ${max} de caractere`)
  return value
}

const isComplete = (u) =>
  Boolean(u.full_name && u.bio && u.avatar_url && u.faculty && u.study_year)

function findUser(id) {
  return db.users.find((u) => u.id === id && (isComplete(u) || u.role === 'admin')) ??
    fail(404, 'studentul nu există')
}
const findPost = (id) => db.posts.find((p) => p.id === id) ?? fail(404, 'postarea nu există')
const findGroup = (id) => db.groups.find((g) => g.id === id) ?? fail(404, 'grupul nu există')

const findFollow = (from, to) => db.follows.find((f) => f.from === from && f.to === to)
const findMember = (groupId, userId) =>
  db.members.find((m) => m.group_id === groupId && m.user_id === userId)

function canView(viewer, target) {
  if (target.visibility === 'public') return true
  if (!viewer) return false
  if (viewer.id === target.id || viewer.role === 'admin') return true
  return findFollow(viewer.id, target.id)?.status === 'accepted'
}

const brief = (u) => ({ id: u.id, full_name: u.full_name, bio: u.bio, avatar_url: u.avatar_url })

const showMe = (u) => ({
  ...brief(u),
  email: u.email,
  role: u.role,
  faculty: u.faculty,
  study_year: u.study_year,
  visibility: u.visibility,
  profile_complete: isComplete(u),
  pending_requests: db.follows.filter((f) => f.to === u.id && f.status === 'pending').length,
})

function showUser(viewer, u) {
  let relation = 'none'
  if (viewer?.id === u.id) relation = 'self'
  else if (viewer) relation = findFollow(viewer.id, u.id)?.status ?? 'none'

  const full = canView(viewer, u)
  const base = { ...brief(u), visibility: u.visibility, relation, full }
  if (!full) return base

  return {
    ...base,
    faculty: u.faculty,
    study_year: u.study_year,
    followers_count: db.follows.filter((f) => f.to === u.id && f.status === 'accepted').length,
    following_count: db.follows.filter((f) => f.from === u.id && f.status === 'accepted').length,
    posts_count: db.posts.filter((p) => p.author_id === u.id).length,
    groups: db.members
      .filter((m) => m.user_id === u.id && m.status === 'accepted')
      .map((m) => findGroup(m.group_id))
      .map((g) => ({ id: g.id, name: g.name, subject: g.subject })),
  }
}

function showPost(viewer, p) {
  const likes = db.likes.filter((l) => l.post_id === p.id)
  const { author_id, ...rest } = p
  return {
    ...rest,
    author: brief(db.users.find((u) => u.id === author_id)),
    likes_count: likes.length,
    liked_by_me: likes.some((l) => l.user_id === viewer?.id),
  }
}

function showGroup(viewer, g) {
  const { moderator_id, ...rest } = g
  const mine = findMember(g.id, viewer.id)
  return {
    ...rest,
    moderator: brief(db.users.find((u) => u.id === moderator_id)),
    members_count: db.members.filter((m) => m.group_id === g.id && m.status === 'accepted').length,
    my_status: moderator_id === viewer.id ? 'moderator' : (mine?.status ?? 'none'),
  }
}

const groupUsers = (groupId, status) =>
  db.members
    .filter((m) => m.group_id === groupId && m.status === status)
    .map((m) => brief(db.users.find((u) => u.id === m.user_id)))

const routes = []
const on = (method, path, access, handler) => {
  const pattern = new RegExp('^' + path.replace(/:(\w+)/g, '(?<$1>\\d+)') + '$')
  routes.push({ method, pattern, access, handler })
}

on('GET', '/health', 'public', () => [200, { status: 'ok' }])

on('POST', '/register', 'public', ({ body }) => {
  const email = String(body?.email ?? '').trim().toLowerCase()
  const password = String(body?.password ?? '')
  if (!/^\S+@\S+\.\S+$/.test(email)) fail(400, 'email invalid')
  const bytes = new TextEncoder().encode(password).length
  if (bytes < 8 || bytes > 72) fail(400, 'parola trebuie să aibă între 8 și 72 de octeți')
  if (db.users.some((u) => u.email === email)) fail(409, 'există deja un cont cu acest email')
  const user = {
    id: nextId(), email, password, role: 'student', full_name: '', bio: '', avatar_url: '',
    faculty: '', study_year: null, visibility: 'public', created_at: now(),
  }
  db.users.push(user)
  return [201, showMe(user)]
})

on('POST', '/login', 'public', ({ body }) => {
  const email = String(body?.email ?? '').trim().toLowerCase()
  const user = db.users.find((u) => u.email === email && u.password === body?.password)
  if (!user) fail(401, 'email sau parolă greșite')
  sessionUserId = user.id
  return [200, showMe(user)]
})

on('POST', '/logout', 'user', () => {
  sessionUserId = null
  return [204]
})

on('GET', '/me', 'user', ({ me }) => [200, showMe(me)])

on('PUT', '/me/profile', 'user', ({ me, body }) => {
  let email = me.email
  if (body?.email !== undefined) {
    email = String(body.email ?? '').trim().toLowerCase()
    if (!/^\S+@\S+\.\S+$/.test(email)) fail(400, 'email invalid')
    if (db.users.some((u) => u.email === email && u.id !== me.id)) {
      fail(409, 'există deja un cont cu acest email')
    }
  }
  const full_name = text(body, 'full_name', 'numele', 3, 100)
  const bio = text(body, 'bio', 'descrierea', 1, 300)
  const faculty = text(body, 'faculty', 'facultatea', 2, 100)
  const study_year = body.study_year
  if (!Number.isInteger(study_year) || study_year < 1 || study_year > 6) {
    fail(400, 'anul de studiu trebuie să fie între 1 și 6')
  }
  if (!['public', 'private'].includes(body.visibility)) fail(400, 'vizibilitate invalidă')

  const becomesPublic = me.visibility === 'private' && body.visibility === 'public'
  Object.assign(me, { email, full_name, bio, faculty, study_year, visibility: body.visibility })
  if (becomesPublic) {
    for (const f of db.follows) if (f.to === me.id) f.status = 'accepted'
  }
  return [200, showMe(me)]
})

on('PUT', '/me/avatar', 'user', async ({ me, body }) => {
  const file = body?.get?.('avatar')
  if (!file) fail(400, 'lipsește fotografia')
  if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type)) {
    fail(415, 'fotografia trebuie să fie JPEG, PNG sau WebP')
  }
  if (file.size > MAX_AVATAR) fail(413, 'fotografia poate avea cel mult 2 MB')
  const bytes = new Uint8Array(await file.arrayBuffer())
  let binary = ''
  for (const b of bytes) binary += String.fromCharCode(b)
  me.avatar_url = `data:${file.type};base64,${btoa(binary)}`
  return [200, showMe(me)]
})

on('GET', '/users', 'public', ({ me, params }) => {
  const q = normalize(params.get('q') ?? '')
  const faculty = normalize(params.get('faculty') ?? '')
  const rawYear = (params.get('study_year') ?? '').trim()
  let studyYear = 0
  if (rawYear !== '') {
    studyYear = Number(rawYear)
    if (!Number.isInteger(studyYear) || studyYear < 1 || studyYear > 6) {
      fail(400, 'anul de studiu trebuie să fie între 1 și 6')
    }
  }
  const sort = params.get('sort') || 'name'
  if (!['name', 'newest'].includes(sort)) fail(400, 'criteriu de sortare invalid')
  if (!q && !faculty && !studyYear) fail(400, 'scrie un nume sau alege un filtru')

  const found = db.users
    .filter((u) => {
      if (!isComplete(u)) return false
      if (q && !normalize(u.full_name).includes(q)) return false
      if (faculty || studyYear) {
        if (!canView(me, u)) return false
        if (faculty && !normalize(u.faculty).includes(faculty)) return false
        if (studyYear && u.study_year !== studyYear) return false
      }
      return true
    })
    .sort((a, b) =>
      sort === 'newest'
        ? byNewest(a, b)
        : normalize(a.full_name).localeCompare(normalize(b.full_name)) || a.id - b.id,
    )
  const page = paginate(found, params)
  return [200, { ...page, items: page.items.map((u) => showUser(me, u)) }]
})

on('GET', '/users/:id', 'public', ({ me, id }) => [200, showUser(me, findUser(id))])

on('GET', '/users/:id/posts', 'public', ({ me, id, params }) => {
  const user = findUser(id)
  if (!canView(me, user)) fail(403, 'profilul este privat')
  const posts = filterAndSortPosts(db.posts.filter((p) => p.author_id === id), params)
  const page = paginate(posts, params)
  return [200, { ...page, items: page.items.map((p) => showPost(me, p)) }]
})

on('POST', '/users/:id/follow', 'member', ({ me, id }) => {
  const target = findUser(id)
  if (target.id === me.id) fail(400, 'nu te poți urmări pe tine')
  if (findFollow(me.id, id)) fail(409, 'urmărești deja acest student sau ai o cerere trimisă')
  const status = target.visibility === 'public' ? 'accepted' : 'pending'
  db.follows.push({ from: me.id, to: id, status, created_at: now() })
  return [201, { status }]
})

on('DELETE', '/users/:id/follow', 'member', ({ me, id }) => {
  const found = findFollow(me.id, id) ?? fail(404, 'nu urmărești acest student')
  db.follows = db.follows.filter((f) => f !== found)
  return [204]
})

on('GET', '/me/follow-requests', 'member', ({ me }) => [200, {
  items: db.follows
    .filter((f) => f.to === me.id && f.status === 'pending')
    .map((f) => brief(db.users.find((u) => u.id === f.from))),
}])

const pendingFollow = (from, to) => {
  const found = findFollow(from, to)
  return found?.status === 'pending' ? found : fail(404, 'cererea nu mai există')
}

on('PUT', '/me/follow-requests/:id', 'member', ({ me, id }) => {
  pendingFollow(id, me.id).status = 'accepted'
  return [200, { status: 'accepted' }]
})

on('DELETE', '/me/follow-requests/:id', 'member', ({ me, id }) => {
  const found = pendingFollow(id, me.id)
  db.follows = db.follows.filter((f) => f !== found)
  return [204]
})

function filterAndSortPosts(list, params) {
  const q = normalize(params.get('q') ?? '')
  const kind = (params.get('kind') ?? '').trim()
  if (kind && !['rezumat', 'exercitiu', 'explicatie'].includes(kind)) {
    fail(400, 'tip de material invalid')
  }
  const subject = normalize(params.get('subject') ?? '')
  const sort = params.get('sort') || 'newest'
  if (!['newest', 'oldest', 'updated', 'popular', 'title'].includes(sort)) {
    fail(400, 'criteriu de sortare invalid')
  }

  const likesOf = (postId) => db.likes.filter((l) => l.post_id === postId).length

  return list
    .filter((p) => {
      if (q && !normalize(p.title).includes(q)) return false
      if (kind && p.kind !== kind) return false
      if (subject && normalize(p.subject) !== subject) return false
      return true
    })
    .sort((a, b) => {
      if (sort === 'oldest') return a.created_at - b.created_at || a.id - b.id
      if (sort === 'updated') {
        const ua = a.updated_at ?? a.created_at
        const ub = b.updated_at ?? b.created_at
        return ub - ua || b.id - a.id
      }
      if (sort === 'popular') return likesOf(b.id) - likesOf(a.id) || byNewest(a, b)
      if (sort === 'title') return normalize(a.title).localeCompare(normalize(b.title)) || a.id - b.id
      return byNewest(a, b)
    })
}

on('GET', '/posts', 'public', ({ me, params }) => {
  const publicPosts = db.posts.filter((p) => {
    const author = db.users.find((u) => u.id === p.author_id)
    return author && isComplete(author) && author.visibility === 'public'
  })
  const filtered = filterAndSortPosts(publicPosts, params)
  const page = paginate(filtered, params)
  return [200, { ...page, items: page.items.map((p) => showPost(me, p)) }]
})

on('GET', '/subjects', 'public', ({ params }) => {
  const limit = Number(params.get('limit') ?? 20)
  if (!Number.isInteger(limit) || limit < 1 || limit > 50) fail(400, 'limită invalidă')
  const groups = new Map()
  for (const p of db.posts) {
    const author = db.users.find((u) => u.id === p.author_id)
    if (!author || !isComplete(author) || author.visibility !== 'public') continue
    const key = normalize(p.subject)
    if (!key) continue
    const entry = groups.get(key) ?? { key, subject: p.subject, posts_count: 0 }
    if (p.subject < entry.subject) entry.subject = p.subject
    entry.posts_count += 1
    groups.set(key, entry)
  }
  const items = [...groups.values()]
    .sort((a, b) => b.posts_count - a.posts_count || a.key.localeCompare(b.key))
    .slice(0, limit)
    .map(({ subject, posts_count }) => ({ subject, posts_count }))
  return [200, { items }]
})

on('GET', '/feed', 'member', ({ me, params }) => {
  const followed = db.posts.filter((p) => findFollow(me.id, p.author_id)?.status === 'accepted')
  const posts = filterAndSortPosts(followed, params)
  const page = paginate(posts, params)
  return [200, { ...page, items: page.items.map((p) => showPost(me, p)) }]
})

function readPost(body) {
  if (!['rezumat', 'exercitiu', 'explicatie'].includes(body?.kind)) fail(400, 'tip de material invalid')
  return {
    kind: body.kind,
    title: text(body, 'title', 'titlul', 3, 150),
    subject: text(body, 'subject', 'materia', 2, 100),
    content: text(body, 'content', 'conținutul', 1, 10000),
  }
}

function visiblePost(me, id) {
  const post = findPost(id)
  const author = db.users.find((u) => u.id === post.author_id)
  if (!canView(me, author)) fail(403, 'postarea aparține unui profil privat')
  return post
}

on('GET', '/posts/:id', 'public', ({ me, id }) => [200, showPost(me, visiblePost(me, id))])

on('POST', '/posts', 'member', ({ me, body }) => {
  const ts = now()
  const post = { id: nextId(), author_id: me.id, ...readPost(body), created_at: ts, updated_at: ts }
  db.posts.push(post)
  return [201, showPost(me, post)]
})

on('PUT', '/posts/:id', 'user', ({ me, id, body }) => {
  const post = findPost(id)
  if (post.author_id !== me.id && me.role !== 'admin') fail(403, 'poți modifica doar postările tale')
  Object.assign(post, readPost(body), { updated_at: now() })
  return [200, showPost(me, post)]
})

function removePost(id) {
  db.posts = db.posts.filter((p) => p.id !== id)
  db.likes = db.likes.filter((l) => l.post_id !== id)
}

on('DELETE', '/posts/:id', 'user', ({ me, id }) => {
  const post = findPost(id)
  if (post.author_id !== me.id && me.role !== 'admin') fail(403, 'poți șterge doar postările tale')
  removePost(id)
  return [204]
})

on('PUT', '/posts/:id/like', 'member', ({ me, id }) => {
  visiblePost(me, id)
  if (!db.likes.some((l) => l.post_id === id && l.user_id === me.id)) {
    db.likes.push({ post_id: id, user_id: me.id })
  }
  return [204]
})

on('DELETE', '/posts/:id/like', 'member', ({ me, id }) => {
  visiblePost(me, id)
  db.likes = db.likes.filter((l) => !(l.post_id === id && l.user_id === me.id))
  return [204]
})

on('GET', '/groups', 'user', ({ me, params }) => {
  const q = normalize(params.get('q') ?? '')
  const found = db.groups
    .filter((g) => normalize(g.name + ' ' + g.subject).includes(q))
    .sort(byNewest)
  const page = paginate(found, params)
  return [200, { ...page, items: page.items.map((g) => showGroup(me, g)) }]
})

on('GET', '/groups/:id', 'user', ({ me, id }) => {
  const group = findGroup(id)
  return [200, { ...showGroup(me, group), members: groupUsers(id, 'accepted') }]
})

on('POST', '/groups', 'member', ({ me, body }) => {
  const group = {
    id: nextId(),
    moderator_id: me.id,
    name: text(body, 'name', 'denumirea', 3, 100),
    subject: text(body, 'subject', 'materia', 2, 100),
    description: text(body, 'description', 'descrierea', 10, 500),
    created_at: now(),
  }
  db.groups.push(group)
  db.members.push({ group_id: group.id, user_id: me.id, status: 'accepted' })
  return [201, showGroup(me, group)]
})

function removeGroup(id) {
  db.groups = db.groups.filter((g) => g.id !== id)
  db.members = db.members.filter((m) => m.group_id !== id)
}

on('DELETE', '/groups/:id', 'user', ({ me, id }) => {
  const group = findGroup(id)
  if (group.moderator_id !== me.id && me.role !== 'admin') {
    fail(403, 'doar moderatorul poate șterge grupul')
  }
  removeGroup(id)
  return [204]
})

on('POST', '/groups/:id/join', 'member', ({ me, id }) => {
  findGroup(id)
  if (findMember(id, me.id)) fail(409, 'ești deja în grup sau ai o cerere trimisă')
  db.members.push({ group_id: id, user_id: me.id, status: 'pending' })
  return [201, { status: 'pending' }]
})

on('DELETE', '/groups/:id/join', 'member', ({ me, id }) => {
  if (findGroup(id).moderator_id === me.id) fail(409, 'moderatorul nu poate părăsi grupul')
  const found = findMember(id, me.id) ?? fail(404, 'nu faci parte din grup')
  db.members = db.members.filter((m) => m !== found)
  return [204]
})

function moderated(me, id) {
  const group = findGroup(id)
  if (group.moderator_id !== me.id) fail(403, 'doar moderatorul poate face asta')
  return group
}

const memberWith = (groupId, userId, status) => {
  const found = findMember(groupId, userId)
  return found?.status === status ? found : fail(404, 'studentul nu este în această listă')
}

on('GET', '/groups/:id/requests', 'member', ({ me, id }) => {
  moderated(me, id)
  return [200, { items: groupUsers(id, 'pending') }]
})

on('PUT', '/groups/:id/requests/:userId', 'member', ({ me, id, userId }) => {
  moderated(me, id)
  memberWith(id, userId, 'pending').status = 'accepted'
  return [200, { status: 'accepted' }]
})

on('DELETE', '/groups/:id/requests/:userId', 'member', ({ me, id, userId }) => {
  moderated(me, id)
  const found = memberWith(id, userId, 'pending')
  db.members = db.members.filter((m) => m !== found)
  return [204]
})

on('DELETE', '/groups/:id/members/:userId', 'member', ({ me, id, userId }) => {
  if (moderated(me, id).moderator_id === userId) fail(409, 'moderatorul nu poate fi eliminat')
  const found = memberWith(id, userId, 'accepted')
  db.members = db.members.filter((m) => m !== found)
  return [204]
})

on('GET', '/admin/users', 'admin', ({ params }) => {
  const page = paginate([...db.users].sort((a, b) => a.id - b.id), params)
  return [200, {
    ...page,
    items: page.items.map((u) => ({ ...showMe(u), created_at: u.created_at })),
  }]
})

on('DELETE', '/admin/users/:id', 'admin', ({ id }) => {
  const user = db.users.find((u) => u.id === id) ?? fail(404, 'contul nu există')
  if (user.role === 'admin') fail(403, 'un cont de administrator nu poate fi șters')
  for (const p of db.posts.filter((p) => p.author_id === id)) removePost(p.id)
  for (const g of db.groups.filter((g) => g.moderator_id === id)) removeGroup(g.id)
  db.likes = db.likes.filter((l) => l.user_id !== id)
  db.members = db.members.filter((m) => m.user_id !== id)
  db.follows = db.follows.filter((f) => f.from !== id && f.to !== id)
  db.users = db.users.filter((u) => u.id !== id)
  return [204]
})

export async function handle(method, url, body) {
  const [path, search] = url.split('?')
  try {
    const route = routes.find((r) => r.method === method && r.pattern.test(path)) ??
      fail(404, 'rută inexistentă')
    const me = db.users.find((u) => u.id === sessionUserId) ?? null
    if (route.access !== 'public' && !me) fail(401, 'autentificare necesară')
    if (route.access === 'admin' && me.role !== 'admin') fail(403, 'acces interzis')
    if (route.access === 'member' && !isComplete(me)) fail(403, 'completează-ți mai întâi profilul')

    const { id, userId } = path.match(route.pattern).groups ?? {}
    const [status, data = null] = await route.handler({
      me, body, params: new URLSearchParams(search), id: Number(id), userId: Number(userId),
    })
    if (method !== 'GET') save()
    return { status, data: structuredClone(data) }
  } catch (error) {
    if (error instanceof HttpError) return { status: error.status, data: { error: error.message } }
    console.error(error)
    return { status: 500, data: { error: 'eroare internă' } }
  }
}
