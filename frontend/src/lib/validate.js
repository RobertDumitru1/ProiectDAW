// Verificări făcute înainte de trimitere, ca utilizatorul să afle imediat ce lipsește.
// Serverul le repetă: verificarea din browser poate fi ocolită.
// Fiecare funcție întoarce un obiect { câmp: mesaj }; obiect gol înseamnă date corecte.

export const AVATAR_TYPES = ['image/jpeg', 'image/png', 'image/webp']
export const AVATAR_MAX_BYTES = 2 * 1024 * 1024

function checkText(errors, values, field, min, max, message) {
  const length = values[field].trim().length
  if (length < min) errors[field] = message
  else if (length > max) errors[field] = `Folosește cel mult ${max} de caractere (acum sunt ${length}).`
}

export function validateLogin({ email, password }) {
  const errors = {}
  if (!email.trim()) errors.email = 'Scrie adresa de email.'
  if (!password) errors.password = 'Scrie parola.'
  return errors
}

export function validateRegister({ email, password, confirm }) {
  const errors = {}
  if (!/^\S+@\S+\.\S+$/.test(email.trim())) {
    errors.email = 'Scrie o adresă de email validă, de exemplu ana@student.ro.'
  }
  // bcrypt numără octeți, nu caractere: "ă" ocupă doi.
  const bytes = new TextEncoder().encode(password).length
  if (bytes < 8) errors.password = 'Parola trebuie să aibă cel puțin 8 caractere.'
  else if (bytes > 72) errors.password = 'Parola este prea lungă (maximum 72 de octeți).'
  if (confirm !== password) errors.confirm = 'Parolele nu sunt la fel.'
  return errors
}

export function validateAvatar(file) {
  if (!AVATAR_TYPES.includes(file.type)) return 'Alege o fotografie JPEG, PNG sau WebP.'
  if (file.size > AVATAR_MAX_BYTES) return 'Fotografia are peste 2 MB. Alege una mai mică.'
  return ''
}

export function validateProfile(values, hasAvatar) {
  const errors = {}
  if (!hasAvatar) errors.avatar = 'Adaugă o fotografie de profil.'
  checkText(errors, values, 'full_name', 3, 100, 'Scrie numele complet.')
  checkText(errors, values, 'bio', 1, 300, 'Scrie câteva cuvinte despre tine.')
  checkText(errors, values, 'faculty', 2, 100, 'Scrie facultatea.')
  const year = Number(values.study_year)
  if (!Number.isInteger(year) || year < 1 || year > 6) errors.study_year = 'Alege un an între 1 și 6.'
  return errors
}

export function validatePost(values) {
  const errors = {}
  checkText(errors, values, 'title', 3, 150, 'Titlul trebuie să aibă cel puțin 3 caractere.')
  checkText(errors, values, 'subject', 2, 100, 'Scrie materia.')
  checkText(errors, values, 'content', 1, 10000, 'Scrie conținutul materialului.')
  return errors
}

export function validateGroup(values) {
  const errors = {}
  checkText(errors, values, 'name', 3, 100, 'Denumirea trebuie să aibă cel puțin 3 caractere.')
  checkText(errors, values, 'subject', 2, 100, 'Scrie materia.')
  checkText(errors, values, 'description', 10, 500, 'Descrie grupul în cel puțin 10 caractere.')
  return errors
}

export const isValid = (errors) => Object.keys(errors).length === 0
