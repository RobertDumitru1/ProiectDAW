import { describe, expect, test } from 'vitest'
import { count, formatTime, preview } from '../src/lib/format'
import { validateAvatar, validatePost, validateProfile, validateRegister } from '../src/lib/validate'

const profile = { full_name: 'Ana Pop', bio: 'Salut', faculty: 'FMI', study_year: '3' }

describe('validateProfile', () => {
  test('acceptă un profil complet', () => {
    expect(validateProfile(profile, true)).toEqual({})
  })
  test.each(['0', '7', '', '2.5'])('respinge anul de studiu "%s"', (study_year) => {
    expect(validateProfile({ ...profile, study_year }, true)).toHaveProperty('study_year')
  })
  test('cere fotografia', () => {
    expect(validateProfile(profile, false)).toHaveProperty('avatar')
  })
  test('nu acceptă doar spații', () => {
    expect(validateProfile({ ...profile, full_name: '     ' }, true)).toHaveProperty('full_name')
  })
})

describe('validateRegister', () => {
  test('numără octeți, nu caractere', () => {
    const password = 'ă'.repeat(40) // 40 de caractere, 80 de octeți
    expect(validateRegister({ email: 'a@b.ro', password, confirm: password })).toHaveProperty('password')
  })
  test('compară parolele', () => {
    const errors = validateRegister({ email: 'a@b.ro', password: 'parola123', confirm: 'parola124' })
    expect(Object.keys(errors)).toEqual(['confirm'])
  })
})

test('o postare cere titlu și materie', () => {
  const errors = validatePost({ title: '', subject: ' ', content: 'text' })
  expect(Object.keys(errors)).toEqual(['title', 'subject'])
})

test('fotografia are tip și mărime permise', () => {
  expect(validateAvatar({ type: 'image/png', size: 1000 })).toBe('')
  expect(validateAvatar({ type: 'application/pdf', size: 1000 })).not.toBe('')
  expect(validateAvatar({ type: 'image/png', size: 3 * 1024 * 1024 })).not.toBe('')
})

test('count respectă regula cu „de”', () => {
  expect(count(0, 'membru', 'membri')).toBe('0 membri')
  expect(count(1, 'membru', 'membri')).toBe('1 membru')
  expect(count(19, 'membru', 'membri')).toBe('19 membri')
  expect(count(20, 'membru', 'membri')).toBe('20 de membri')
  expect(count(101, 'membru', 'membri')).toBe('101 membri')
  expect(count(100, 'membru', 'membri')).toBe('100 de membri')
})

test('formatTime arată timpul relativ', () => {
  const now = 1_700_000_000_000
  expect(formatTime(1_700_000_000 - 10, now)).toBe('chiar acum')
  expect(formatTime(1_700_000_000 - 7200, now)).toBe('acum 2 ore')
})

test('preview nu taie cuvintele', () => {
  expect(preview('unu doi trei', 9)).toBe('unu doi…')
  expect(preview('unu', 9)).toBe('unu')
})
