export default function Avatar({ user, size = 48 }) {
  const style = { width: size, height: size }
  if (user.avatar_url) {
    return <img className="avatar" src={user.avatar_url} alt="" style={style} />
  }
  return (
    <span className="avatar avatar-empty" style={style} aria-hidden="true">
      {(user.full_name || user.email || '?').charAt(0).toUpperCase()}
    </span>
  )
}
