import React, { useState } from 'react'
import Login from './pages/Login'
import Register from './pages/Register'
import Dashboard from './pages/Dashboard'

export default function App() {
  const [token, setToken] = useState(localStorage.getItem('token'))

  if (!token) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="w-full max-w-md">
          <h1 className="text-2xl mb-4">SmartLog — Please Login</h1>
          <Login onLogin={(t) => { localStorage.setItem('token', t); setToken(t) }} />
          <hr className="my-4" />
          <Register />
        </div>
      </div>
    )
  }

  return <Dashboard token={token} onLogout={() => { localStorage.removeItem('token'); setToken(null) }} />
}