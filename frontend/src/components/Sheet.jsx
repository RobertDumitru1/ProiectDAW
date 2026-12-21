import { useTitle } from '../hooks/useTitle'

// Foaia de caiet pe care stă fiecare pagină: titlu, acțiune opțională, conținut.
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
