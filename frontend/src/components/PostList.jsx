import AsyncView from './AsyncView'
import Pagination from './Pagination'
import PostCard from './PostCard'

// Listă de postări cu paginare, folosită în flux și pe profil.
export default function PostList({ state, empty }) {
  const replace = (changed) => state.setData((data) => ({
    ...data,
    items: data.items.map((p) => (p.id === changed.id ? changed : p)),
  }))

  return (
    <AsyncView state={state} empty={empty}>
      {(data) => (
        <>
          {data.items.map((post) => (
            <PostCard key={post.id} post={post} onChange={replace} onDelete={state.reload} />
          ))}
          <Pagination data={data} />
        </>
      )}
    </AsyncView>
  )
}
