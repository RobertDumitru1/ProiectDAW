export const KINDS = {
  rezumat: 'Rezumat',
  exercitiu: 'Exercițiu rezolvat',
  explicatie: 'Explicație',
}

const relative = new Intl.RelativeTimeFormat('ro', { numeric: 'auto' })
const absolute = new Intl.DateTimeFormat('ro', { day: 'numeric', month: 'long', year: 'numeric' })

// API-ul trimite timpul ca în Lab 8: secunde Unix.
export function formatTime(seconds, now = Date.now()) {
  const minutes = Math.round((now / 1000 - seconds) / 60)
  if (minutes < 1) return 'chiar acum'
  if (minutes < 60) return relative.format(-minutes, 'minute')
  const hours = Math.round(minutes / 60)
  if (hours < 24) return relative.format(-hours, 'hour')
  const days = Math.round(hours / 24)
  if (days < 7) return relative.format(-days, 'day')
  return formatDate(seconds)
}

export const formatDate = (seconds) => absolute.format(new Date(seconds * 1000))

// 1 membru, 5 membri, 20 de membri, 101 membri
export function count(n, one, many) {
  if (n === 1) return `1 ${one}`
  const rest = n % 100
  const needsDe = n !== 0 && (rest === 0 || rest >= 20)
  return `${n} ${needsDe ? 'de ' : ''}${many}`
}

// Primele caractere dintr-un text, fără să taie un cuvânt la mijloc.
export function preview(text, max) {
  if (text.length <= max) return text
  return text.slice(0, max).replace(/\s+\S*$/, '') + '…'
}
