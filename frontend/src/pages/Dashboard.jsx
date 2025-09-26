import React, { useEffect, useState } from 'react'
import { analyzeUpload, listAnalyses } from '../api'
import Chart from '../components/Chart'

export default function Dashboard({ token, onLogout }) {
  const [file, setFile] = useState(null)
  const [result, setResult] = useState(null)
  const [history, setHistory] = useState([])

  useEffect(()=>{
    async function load() {
      try {
        const res = await listAnalyses(token)
        setHistory(res.data)
      } catch(e) { console.error(e) }
    }
    load()
  }, [])

  async function upload(e) {
    e.preventDefault()
    if (!file) return
    const fd = new FormData()
    fd.append('file', file)
    try {
      const res = await analyzeUpload(token, fd)
      setResult(res.data)
    } catch (e) {
      alert('upload error: '+ (e.response?.data || e.message))
    }
  }

  return (
    <div className="p-6">
      <div className="flex justify-between items-center">
        <h2 className="text-xl">Dashboard</h2>
        <div>
          <button className="btn" onClick={onLogout}>Logout</button>
        </div>
      </div>

      <form onSubmit={upload} className="my-4">
        <input type="file" onChange={e=>setFile(e.target.files[0])} />
        <button className="btn ml-2">Analyze</button>
      </form>

      {result && (
        <div>
          <h3>Result</h3>
          <div>Errors: {result.error_count}</div>
          <div>Anomalies: {result.anomalies?.length || 0}</div>
          <Chart points={result.per_minute_count} anomalies={result.anomalies} />
        </div>
      )}

      <h3 className="mt-6">History</h3>
      <ul>
        {history.map(h=> (
          <li key={h.id}>{new Date(h.created_at).toLocaleString()} - {h.name}</li>
        ))}
      </ul>
    </div>
  )
}