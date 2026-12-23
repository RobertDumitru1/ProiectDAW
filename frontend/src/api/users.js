import { query, request } from './client'

export const searchUsers = (params, page) =>
  request('GET', '/users' + query(typeof params === 'object' ? params : { q: params, page }))

export const getUser = (id) => request('GET', `/users/${id}`)
export const getUserPosts = (id, params) =>
  request('GET', `/users/${id}/posts` + query(typeof params === 'object' ? params : { page: params }))

export const updateProfile = (profile) => request('PUT', '/me/profile', { body: profile })

export function uploadAvatar(file) {
  const form = new FormData()
  form.append('avatar', file)
  return request('PUT', '/me/avatar', { form })
}

export const follow = (id) => request('POST', `/users/${id}/follow`)
export const unfollow = (id) => request('DELETE', `/users/${id}/follow`)

export const getFollowRequests = () => request('GET', '/me/follow-requests')
export const acceptFollow = (id) => request('PUT', `/me/follow-requests/${id}`)
export const rejectFollow = (id) => request('DELETE', `/me/follow-requests/${id}`)
