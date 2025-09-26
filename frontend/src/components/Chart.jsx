import React from 'react'
import { Line } from 'react-chartjs-2'
import { Chart as C, LineElement, PointElement, CategoryScale, LinearScale, TimeScale, Tooltip, Legend } from 'chart.js'
C.register(LineElement, PointElement, CategoryScale, LinearScale, TimeScale, Tooltip, Legend)

export default function Chart({ points = [], anomalies = [] }) {
  const labels = points.map(p=>p.time)
  const data = points.map(p=>p.count)
  return (
    <div style={{ maxWidth: 900 }}>
      <Line data={{ labels, datasets: [{ label: 'errors/min', data }] }} />
    </div>
  )
}