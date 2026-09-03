import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

export async function getSequences() {
  const res = await api.get('/sequences')
  return res.data
}

export async function getSequence(id: string) {
  const res = await api.get(`/sequences/${id}`)
  return res.data
}

export async function createSequence(name: string, company: string, role: string) {
  const res = await api.post('/sequences', { name, company, role })
  return res.data
}
