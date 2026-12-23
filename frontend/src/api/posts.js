import { query, request } from './client'

export const getPosts = (params) => request('GET', '/posts' + query(params ?? {}))
export const getSubjects = (limit) => request('GET', '/subjects' + query({ limit }))

export const getFeed = (params) =>
  request('GET', '/feed' + query(typeof params === 'object' ? params : { page: params }))

export const getPost = (id) => request('GET', `/posts/${id}`)
export const createPost = (post) => request('POST', '/posts', { body: post })
export const updatePost = (id, post) => request('PUT', `/posts/${id}`, { body: post })
export const deletePost = (id) => request('DELETE', `/posts/${id}`)

export const likePost = (id) => request('PUT', `/posts/${id}/like`)
export const unlikePost = (id) => request('DELETE', `/posts/${id}/like`)
