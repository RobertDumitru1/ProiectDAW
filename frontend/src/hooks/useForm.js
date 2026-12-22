import { useState } from 'react'
import { isValid } from '../lib/validate'

export function useForm(initial) {
  const [values, setValues] = useState(initial)
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)

  const clearError = (name) => setErrors((e) => ({ ...e, [name]: undefined, form: undefined }))

  function change(event) {
    const { name, value } = event.target
    setValues((v) => ({ ...v, [name]: value }))
    clearError(name)
  }

  const field = (name) => ({ name, value: values[name], onChange: change, error: errors[name] })

  const submit = (validate, send, explain) => async (event) => {
    event.preventDefault()
    const found = validate(values)
    setErrors(found)
    if (!isValid(found)) return
    setBusy(true)
    try {
      await send(values)
    } catch (error) {
      setErrors(explain?.(error) ?? { form: error.message })
      setBusy(false)
    }
  }

  return { values, errors, setErrors, busy, change, field, submit }
}
