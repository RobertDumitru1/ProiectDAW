import { Link } from 'react-router-dom'
import Sheet from '../components/Sheet'

export default function NotFoundPage() {
  return (
    <Sheet title="Pagina nu există" intro="Adresa este greșită sau pagina a fost ștearsă.">
      <div className="section"><Link className="button button-main" to="/">Mergi la prima pagină</Link></div>
    </Sheet>
  )
}
