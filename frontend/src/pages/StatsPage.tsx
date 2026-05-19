import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getStats } from '../api/stats'
import { PieChart, Pie, Cell, BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, LineChart, Line } from 'recharts'

const COLORS = ['#ef4444', '#f97316', '#eab308', '#22c55e', '#3b82f6', '#8b5cf6']

export default function StatsPage() {
  const [autoRefreshKey, setAutoRefreshKey] = useState(0)

  const { data: stats, isLoading, error } = useQuery({
    queryKey: ['stats', autoRefreshKey],
    queryFn: getStats,
    refetchInterval: 60000,
  })

  if (isLoading) return <div className="text-center py-8">加载中...</div>
  if (error) return <div className="text-center py-8 text-red-600">加载失败: {String(error)}</div>
  if (!stats) return <div className="text-center py-8 text-gray-500">暂无统计数据</div>

  const typeData = Object.entries(stats.by_type || {}).map(([name, value]) => ({ name, value }))
  const severityData = Object.entries(stats.by_severity || {}).map(([name, value]) => ({ name, value }))
  const deptData = Object.entries(stats.by_department || {}).map(([name, value]) => ({ name: name.slice(0, 8), value }))
  const trendData = stats.daily_trend || []

  const typeLabels: Record<string, string> = {
    chain_break: '断裂',
    temperature_anomaly: '温度异常',
    undelivered: '积压',
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 py-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Link to="/" className="text-blue-600 hover:text-blue-800">← 返回</Link>
            <h1 className="text-2xl font-bold text-gray-900">统计看板</h1>
          </div>
          <button
            onClick={() => setAutoRefreshKey((k) => k + 1)}
            className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded text-sm"
          >
            刷新数据
          </button>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-6">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">总告警数</p>
            <p className="text-3xl font-bold text-gray-900">{stats.total}</p>
          </div>
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">严重告警</p>
            <p className="text-3xl font-bold text-red-600">{stats.critical}</p>
          </div>
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">断裂事件</p>
            <p className="text-3xl font-bold text-orange-600">{stats.chain_break}</p>
          </div>
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">积压风险</p>
            <p className="text-3xl font-bold text-yellow-600">{stats.undelivered}</p>
          </div>
        </div>

        {trendData.length > 0 && (
          <div className="bg-white rounded-lg shadow mb-6 p-6">
            <h3 className="text-lg font-bold mb-4">告警趋势（近30天）</h3>
            <div className="h-64">
              <ResponsiveContainer width="100%" height="100%">
                <LineChart data={trendData}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                  <YAxis tick={{ fontSize: 12 }} />
                  <Tooltip />
                  <Line type="monotone" dataKey="count" stroke="#3b82f6" strokeWidth={2} dot={{ r: 4 }} />
                </LineChart>
              </ResponsiveContainer>
            </div>
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
          <div className="bg-white rounded-lg shadow p-6">
            <h3 className="text-lg font-bold mb-4">告警类型分布</h3>
            {typeData.length > 0 ? (
              <div className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={typeData}
                      cx="50%"
                      cy="50%"
                      labelLine={false}
                      label={({ name, percent }) => `${typeLabels[name] || name} ${(percent * 100).toFixed(0)}%`}
                      outerRadius={80}
                      fill="#8884d8"
                      dataKey="value"
                    >
                      {typeData.map((_, index) => (
                        <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                      ))}
                    </Pie>
                    <Tooltip />
                  </PieChart>
                </ResponsiveContainer>
              </div>
            ) : (
              <div className="h-64 flex items-center justify-center text-gray-500">暂无数据</div>
            )}
          </div>

          <div className="bg-white rounded-lg shadow p-6">
            <h3 className="text-lg font-bold mb-4">严重度分布</h3>
            {severityData.length > 0 ? (
              <div className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={severityData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="name" tick={{ fontSize: 12 }} />
                    <YAxis tick={{ fontSize: 12 }} />
                    <Tooltip />
                    <Bar dataKey="value" fill="#3b82f6" />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            ) : (
              <div className="h-64 flex items-center justify-center text-gray-500">暂无数据</div>
            )}
          </div>
        </div>

        {deptData.length > 0 && (
          <div className="bg-white rounded-lg shadow mb-6 p-6">
            <h3 className="text-lg font-bold mb-4">科室告警排名 TOP5</h3>
            <div className="h-64">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={deptData.slice(0, 5)} layout="vertical">
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis type="number" tick={{ fontSize: 12 }} />
                  <YAxis type="category" dataKey="name" tick={{ fontSize: 12 }} width={80} />
                  <Tooltip />
                  <Bar dataKey="value" fill="#8b5cf6" />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </div>
        )}

        <div className="text-center">
          <Link to="/" className="inline-block px-6 py-2 bg-gray-600 hover:bg-gray-700 text-white rounded">
            返回首页
          </Link>
        </div>
      </main>
    </div>
  )
}