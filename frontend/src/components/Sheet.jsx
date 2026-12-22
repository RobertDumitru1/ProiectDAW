import { useTitle } from '../hooks/useTitle'

export default function Sheet({ title, intro, action, children }) {
  useTitle(title)
  return (
    <article className="sheet">
      <header className="sheet-head">
        <div>
          <h1>{title}</h1>
          {intro && <p className="intro">{intro}</p>}
        </div>
        {action}
      </header>
      {children}
    </article>
  )
}
