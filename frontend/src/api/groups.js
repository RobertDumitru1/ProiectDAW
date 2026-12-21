import { query, request } from './client'

export const getGroups = (q, page) => request('GET', '/groups' + query({ q, page }))
export const getGroup = (id) => request('GET', `/groups/${id}`)
export const createGroup = (group) => request('POST', '/groups', { body: group })
export const deleteGroup = (id) => request('DELETE', `/groups/${id}`)

export const joinGroup = (id) => request('POST', `/groups/${id}/join`)
export const leaveGroup = (id) => request('DELETE', `/groups/${id}/join`)

export const getGroupRequests = (id) => request('GET', `/groups/${id}/requests`)
export const acceptMember = (id, userId) => request('PUT', `/groups/${id}/requests/${userId}`)
export const rejectMember = (id, userId) => request('DELETE', `/groups/${id}/requests/${userId}`)
export const removeMember = (id, userId) => request('DELETE', `/groups/${id}/members/${userId}`)
