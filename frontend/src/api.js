import axios from 'axios'

const API = axios.create({ baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api' })

export const login = (u) => API.post('/login', u)
export const register = (u) => API.post('/register', u)
export const analyzeUpload = (token, formData) => API.post('/analyze', formData, { headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'multipart/form-data' } })
export const listAnalyses = (token) => API.get('/analyses', { headers: { Authorization: 'Bearer ' + token } })

export default API