import { useSearchParams } from 'react-router-dom'

// Pagina curentă stă în adresă (?page=2), deci funcționează butonul Înapoi și linkurile trimise.
export function usePage() {
  const [params] = useSearchParams()
  const page = Number(params.get('page'))
  return Number.isInteger(page) && page > 0 ? page : 1
}

export default function Pagination({ data }) {
  const [params, setParams] = useSearchParams()
  const pages = Math.ceil(data.total / data.limit)
  if (pages <= 1) return null

  function go(page) {
    const next = new URLSearchParams(params)
    next.set('page', page)
    setParams(next)
    window.scrollTo(0, 0)
  }

  return (
    <nav className="pagination" aria-label="Pagini">
      <button className="button" disabled={data.page <= 1} onClick={() => go(data.page - 1)}>
        Pagina anterioară
      </button>
      <span>Pagina {data.page} din {pages}</span>
      <button className="button" disabled={data.page >= pages} onClick={() => go(data.page + 1)}>
        Pagina următoare
      </button>
    </nav>
  )
}
