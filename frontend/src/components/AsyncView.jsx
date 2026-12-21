// Tratează într-un singur loc cele patru situații ale unei liste sau pagini:
// eroare, încărcare, listă goală, date.
//   <AsyncView state={feed} empty={<p>...</p>}>{(data) => ...}</AsyncView>
export default function AsyncView({ state, empty, children }) {
  if (state.error) {
    const canRetry = ![403, 404].includes(state.error.status)
    return (
      <div className="notice" role="alert">
        <p>{capitalize(state.error.message)}</p>
        {canRetry && <button className="button" onClick={state.reload}>Încearcă din nou</button>}
      </div>
    )
  }
  if (!state.data) return <p className="status" role="status">Se încarcă…</p>
  if (empty && state.data.items.length === 0) return <div className="notice">{empty}</div>
  return children(state.data)
}

const capitalize = (text) => text.charAt(0).toUpperCase() + text.slice(1)
