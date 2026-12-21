import { query, request } from './client'

export const getAccounts = (page) => request('GET', '/admin/users' + query({ page }))
export const deleteAccount = (id) => request('DELETE', `/admin/users/${id}`)
