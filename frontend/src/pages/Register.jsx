import React, { useState } from 'react'
import { register } from '../api'

export default function Register() {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [msg, setMsg] = useState(null)

  async function submit(e) {
    e.preventDefault()
    try {
      await register({ username, password })
      setMsg('Created! You can now login.')
    } catch (e) {
      setMsg('Error: ' + (e.response?.data || e.message))
    }
  }

  return (
    <form onSubmit={submit} className="space-y-3">
      {msg && <div>{msg}</div>}
      <input value={username} onChange={e=>setUsername(e.target.value)} placeholder="username" className="input" />
      <input type="password" value={password} onChange={e=>setPassword(e.target.value)} placeholder="password" className="input" />
      <button className="btn">Register</button>
    </form>
  )
}