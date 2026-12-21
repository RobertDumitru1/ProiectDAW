import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

// Textul căutat stă în adresă (?q=ana), deci rezultatele se pot reîncărca și trimite ca link.
export default function SearchForm({ label, placeholder }) {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const [text, setText] = useState(q)

  useEffect(() => setText(q), [q])

  function handleSubmit(event) {
    event.preventDefault()
    setParams(text.trim() ? { q: text.trim() } : {})
  }

  return (
    <form className="search" role="search" onSubmit={handleSubmit}>
      <input
        type="search"
        aria-label={label}
        placeholder={placeholder}
        value={text}
        onChange={(e) => setText(e.target.value)}
      />
      <button className="button button-main">Caută</button>
    </form>
  )
}
