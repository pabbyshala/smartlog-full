import React, { useState } from 'react'
import { login } from '../api'

export default function Login({ onLogin }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [err, setErr] = useState(null)

  async function submit(e) {
    e.preventDefault()
    try {
      const res = await login({ username, password })
      onLogin(res.data.token)
    } catch (e) {
      setErr(e.response?.data || e.message)
    }
  }

  return (
    <form onSubmit={submit} className="space-y-3">
      {err && <div className="text-red-600">{String(err)}</div>}
      <input value={username} onChange={e=>setUsername(e.target.value)} placeholder="username" className="input" />
      <input type="password" value={password} onChange={e=>setPassword(e.target.value)} placeholder="password" className="input" />
      <button className="btn">Login</button>
    </form>
  )
}