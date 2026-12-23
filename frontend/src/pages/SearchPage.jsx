import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { searchUsers } from '../api/users'
import AsyncView from '../components/AsyncView'
import Pagination, { usePage } from '../components/Pagination'
import Sheet from '../components/Sheet'
import UserRow from '../components/UserRow'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { count } from '../lib/format'

export default function SearchPage() {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const faculty = params.get('faculty') ?? ''
  const studyYear = params.get('study_year') ?? ''
  const sort = params.get('sort') ?? 'name'

  const [nameInput, setNameInput] = useState(q)
  const [facultyInput, setFacultyInput] = useState(faculty)
  const [yearInput, setYearInput] = useState(studyYear)
  const [sortInput, setSortInput] = useState(sort)

  useEffect(() => {
    setNameInput(q)
    setFacultyInput(faculty)
    setYearInput(studyYear)
    setSortInput(sort)
  }, [q, faculty, studyYear, sort])

  function applySearch(next) {
    const clean = {}
    if (next.q.trim()) clean.q = next.q.trim()
    if (next.faculty.trim()) clean.faculty = next.faculty.trim()
    if (next.study_year) clean.study_year = next.study_year
    if (next.sort && next.sort !== 'name') clean.sort = next.sort
    setParams(clean)
  }

  function handleSubmit(event) {
    event.preventDefault()
    applySearch({
      q: nameInput,
      faculty: facultyInput,
      study_year: yearInput,
      sort: sortInput,
    })
  }

  function handleReset() {
    setNameInput('')
    setFacultyInput('')
    setYearInput('')
    setSortInput('name')
    setParams({})
  }

  const hasCriteria = Boolean(q || faculty || studyYear)

  return (
    <Sheet title="Caută studenți" intro="Caută după nume (fără diacritice) sau filtrează după facultate și an de studiu.">
      <form className="section search-filters" role="search" onSubmit={handleSubmit}>
        <div className="filters-grid">
          <div className="field">
            <label htmlFor="search-q">Nume student</label>
            <input
              id="search-q"
              type="search"
              placeholder="de exemplu Ana sau Popescu"
              value={nameInput}
              onChange={(e) => setNameInput(e.target.value)}
            />
          </div>

          <div className="field">
            <label htmlFor="search-faculty">Facultate</label>
            <input
              id="search-faculty"
              type="search"
              placeholder="de exemplu Automatică sau FMI"
              value={facultyInput}
              onChange={(e) => setFacultyInput(e.target.value)}
            />
          </div>

          <div className="field">
            <label htmlFor="search-year">An de studiu</label>
            <select
              id="search-year"
              value={yearInput}
              onChange={(e) => setYearInput(e.target.value)}
            >
              <option value="">Toți anii</option>
              {[1, 2, 3, 4, 5, 6].map((y) => (
                <option key={y} value={String(y)}>Anul {y}</option>
              ))}
            </select>
          </div>

          <div className="field">
            <label htmlFor="search-sort">Sortare</label>
            <select
              id="search-sort"
              value={sortInput}
              onChange={(e) => setSortInput(e.target.value)}
            >
              <option value="name">Alfabetic (A–Z)</option>
              <option value="newest">Cei mai noi</option>
            </select>
          </div>
        </div>

        <div className="actions">
          <button className="button button-main">Caută</button>
          {(hasCriteria || nameInput || facultyInput || yearInput) && (
            <button type="button" className="button" onClick={handleReset}>Șterge filtrele</button>
          )}
        </div>
      </form>

      {hasCriteria && <Results q={q} faculty={faculty} studyYear={studyYear} sort={sort} />}
    </Sheet>
  )
}

function Results({ q, faculty, studyYear, sort }) {
  const { me } = useAuth()
  const page = usePage()
  const results = useLoad(
    () => searchUsers({ q, faculty, study_year: studyYear, sort, page }),
    [q, faculty, studyYear, sort, page, me?.id],
  )

  return (
    <AsyncView state={results} empty={<p>Niciun student nu corespunde criteriilor alese.</p>}>
      {(data) => (
        <>
          <p className="section muted">{count(data.total, 'student găsit', 'studenți găsiți')}</p>
          <ul className="list">
            {data.items.map((user) => <UserRow key={user.id} user={user} />)}
          </ul>
          <Pagination data={data} />
        </>
      )}
    </AsyncView>
  )
}
