// Regulile din cerință, verificate pe backendul simulat.
// Aceleași scenarii sunt un bun punct de plecare pentru testele httptest din Go.

import { beforeEach, describe, expect, test } from 'vitest'
import { handle, resetMock } from '../src/mock/server'

const ANA = 2, MIHAI = 3, STEFAN = 4, RADU = 8 // Mihai are profil privat
const GROUP = 201 // moderat de Ana; Radu are cerere în așteptare

const login = (name) => handle('POST', '/login', { email: `${name}@demo.ro`, password: 'parola123' })
const status = async (...request) => (await handle(...request)).status
const data = async (...request) => (await handle(...request)).data

beforeEach(resetMock)

describe('căutare și vizibilitate', () => {
  test('un vizitator caută după o parte din nume, fără diacritice', async () => {
    const { items } = await data('GET', '/users?q=stefan')
    expect(items.map((u) => u.full_name).sort()).toEqual(['Ștefan Munteanu', 'Ștefania Dobre'])
  })

  test('profilul privat arată doar datele de bază', async () => {
    const user = await data('GET', `/users/${MIHAI}`)
    expect(Object.keys(user).sort()).toEqual(
      ['avatar_url', 'bio', 'full', 'full_name', 'id', 'relation', 'visibility'])
    expect(await status('GET', `/users/${MIHAI}/posts`)).toBe(403)
  })

  test('profilul public arată tot, dar niciodată emailul', async () => {
    const user = await data('GET', `/users/${ANA}`)
    expect(user).toMatchObject({ full: true, study_year: 3 })
    expect(user).not.toHaveProperty('email')
    expect(await status('GET', `/users/${ANA}/posts`)).toBe(200)
  })
})

describe('urmărire', () => {
  test('profil public: direct', async () => {
    await login('mihai')
    expect(await data('POST', `/users/${ANA}/follow`)).toEqual({ status: 'accepted' })
    expect(await status('POST', `/users/${ANA}/follow`)).toBe(409)
  })

  test('profil privat: cerere, apoi acces după acceptare', async () => {
    await login('ana')
    expect(await data('POST', `/users/${MIHAI}/follow`)).toEqual({ status: 'pending' })
    expect((await data('GET', `/users/${MIHAI}`)).full).toBe(false)

    await login('mihai')
    expect(await status('PUT', `/me/follow-requests/${ANA}`)).toBe(200)

    await login('ana')
    expect((await data('GET', `/users/${MIHAI}`)).full).toBe(true)
  })

  test('trecerea la profil public acceptă cererile în așteptare', async () => {
    await login('mihai')
    const profile = { full_name: 'Mihai Ionescu', bio: 'x', faculty: 'FMI', study_year: 4 }
    expect((await data('GET', '/me')).pending_requests).toBe(2)
    const me = await data('PUT', '/me/profile', { ...profile, visibility: 'public' })
    expect(me.pending_requests).toBe(0)
  })
})

describe('postări', () => {
  test('fluxul conține doar persoanele urmărite, cele mai noi primele', async () => {
    await login('ana')
    const { items } = await data('GET', '/feed')
    const times = items.map((p) => p.created_at)
    expect(times).toEqual([...times].sort((a, b) => b - a))
    expect(items.map((p) => p.author.id)).not.toContain(ANA)
    expect(items.map((p) => p.author.id)).not.toContain(MIHAI)
  })

  test('un like repetat nu se numără de două ori', async () => {
    await login('ana')
    await handle('PUT', '/posts/102/like')
    await handle('PUT', '/posts/102/like')
    expect((await data('GET', '/posts/102')).likes_count).toBe(3)
  })

  test('titlul și materia sunt obligatorii', async () => {
    await login('ana')
    const post = { kind: 'rezumat', title: 'Titlu', subject: 'SO', content: 'text' }
    expect(await status('POST', '/posts', { ...post, title: '' })).toBe(400)
    expect(await status('POST', '/posts', { ...post, subject: '' })).toBe(400)
    expect(await status('POST', '/posts', post)).toBe(201)
  })

  test('nimeni nu modifică postarea altcuiva', async () => {
    await login('ana')
    expect(await status('DELETE', '/posts/101')).toBe(403)
  })
})

describe('grupuri', () => {
  test('doar moderatorul gestionează cererile și membrii', async () => {
    await login('stefan')
    expect(await status('GET', `/groups/${GROUP}/requests`)).toBe(403)
    expect(await status('PUT', `/groups/${GROUP}/requests/${RADU}`)).toBe(403)
    expect(await status('DELETE', `/groups/${GROUP}/members/${ANA}`)).toBe(403)
    expect(await status('DELETE', `/groups/${GROUP}`)).toBe(403)

    await login('ana')
    expect(await status('PUT', `/groups/${GROUP}/requests/${RADU}`)).toBe(200)
    expect(await status('DELETE', `/groups/${GROUP}/members/${RADU}`)).toBe(204)
    expect(await status('DELETE', `/groups/${GROUP}/join`)).toBe(409)
    expect(await status('DELETE', `/groups/${GROUP}`)).toBe(204)
  })

  test('cine creează grupul devine moderator', async () => {
    await login('stefan')
    const group = await data('POST', '/groups',
      { name: 'Rețele', subject: 'Rețele', description: 'Pregătim laboratorul.' })
    expect(group).toMatchObject({ my_status: 'moderator', members_count: 1 })
    expect(group.moderator.id).toBe(STEFAN)
  })
})

describe('roluri', () => {
  test('un cont nou nu poate publica până nu completează profilul', async () => {
    await handle('POST', '/register', { email: 'nou@demo.ro', password: 'parola123' })
    await login('nou')
    expect((await data('GET', '/me')).profile_complete).toBe(false)
    expect(await status('GET', '/feed')).toBe(403)
    expect(await status('GET', '/users?q=nou')).toBe(200)
  })

  test('doar administratorul șterge conturi, cu tot ce țin de ele', async () => {
    expect(await status('GET', '/admin/users')).toBe(401)
    await login('ana')
    expect(await status('DELETE', `/admin/users/${STEFAN}`)).toBe(403)
    await login('admin')
    expect(await status('DELETE', `/admin/users/${STEFAN}`)).toBe(204)
    expect(await status('GET', '/posts/101')).toBe(404)
    expect(await status('GET', '/groups/202')).toBe(404)
  })
})
