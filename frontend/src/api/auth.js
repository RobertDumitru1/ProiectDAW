import { request } from './client'

export const register = (email, password) =>
  request('POST', '/register', { body: { email, password } })

export const login = (email, password) =>
  request('POST', '/login', { body: { email, password } })

export const logout = () => request('POST', '/logout')

export const getMe = () => request('GET', '/me')
