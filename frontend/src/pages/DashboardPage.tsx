import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getAlerts } from '../api/alerts'
import { getStats } from '../api/stats'
import type { ColdChainAlert } from '../types/coldchain'

function AlertRow({ alert }: { alert: ColdChainAlert }) {
  const severityColors = {
    critical: 'bg-red-100 text-red-800',
    warning: 'bg-orange-100 text-orange-800',
    info: 'bg-blue-100 text-blue-800',
  }

  const typeLabels = {
    chain_break: '断裂',
    temperature_anomaly: '温度异常',
    undelivered: '积压',
  }

  return (
    <Link
      to={`/cards/${alert.bag_id}`}
      className="flex items-center justify-between px-4 py-3 hover:bg-gray-50 border-b border-gray-100"
    >
      <div className="flex items-center gap-4">
        <span className="font-mono text-sm">{alert.bag_id}</span>
        <span className={`px-2 py-0.5 rounded text-xs ${severityColors[alert.severity]}`}>
          {alert.severity === 'critical' ? '严重' : alert.severity === 'warning' ? '警告' : '提示'}
        </span>
        <span className="text-sm text-gray-600">{typeLabels[alert.alert_type]}</span>
      </div>
      <span className="text-sm text-gray-500">
        {new Date(alert.triggered_at).toLocaleString('zh-CN')}
      </span>
    </Link>
  )
}

export default function DashboardPage() {
  const [currentTime, setCurrentTime] = useState(new Date())
  const [autoRefreshKey, setAutoRefreshKey] = useState(0)

  useEffect(() => {
    const timer = setInterval(() => setCurrentTime(new Date()), 1000)
    return () => clearInterval(timer)
  }, [])

  const { data: alertsData } = useQuery({
    queryKey: ['alerts', 'recent', autoRefreshKey],
    queryFn: () => getAlerts({ limit: 10 }),
    refetchInterval: 60000,
  })

  const { data: stats } = useQuery({
    queryKey: ['stats', autoRefreshKey],
    queryFn: getStats,
    refetchInterval: 60000,
  })

  const criticalAlerts = alertsData?.alerts.filter((a) => a.severity === 'critical') || []

  return (
    <div className="min-h-screen bg-gray-50">
      {criticalAlerts.length > 0 && (
        <div className="bg-red-600 text-white px-4 py-2 text-center text-sm font-medium">
          紧急告警：当前有 {criticalAlerts.length} 条严重告警需要处理
        </div>
      )}

      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">血链哨兵</h1>
            <p className="text-sm text-gray-500">输血冷链传导断裂告警系统</p>
          </div>
          <div className="text-right">
            <p className="text-lg font-mono">{currentTime.toLocaleTimeString('zh-CN')}</p>
            <p className="text-sm text-gray-500">{currentTime.toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' })}</p>
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-6">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">总告警数</p>
            <p className="text-3xl font-bold text-gray-900">{stats?.total || 0}</p>
          </div>
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">严重告警</p>
            <p className="text-3xl font-bold text-red-600">{stats?.critical || 0}</p>
          </div>
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">断裂事件</p>
            <p className="text-3xl font-bold text-orange-600">{stats?.chain_break || 0}</p>
          </div>
          <div className="bg-white rounded-lg shadow p-4">
            <p className="text-sm text-gray-500">积压风险</p>
            <p className="text-3xl font-bold text-yellow-600">{stats?.undelivered || 0}</p>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
          <Link
            to="/alerts"
            className="bg-blue-600 hover:bg-blue-700 text-white rounded-lg shadow p-6 text-center transition"
          >
            <p className="text-xl font-bold">告警列表</p>
            <p className="text-sm opacity-80">查看所有告警记录</p>
          </Link>
          <Link
            to="/stats"
            className="bg-green-600 hover:bg-green-700 text-white rounded-lg shadow p-6 text-center transition"
          >
            <p className="text-xl font-bold">统计看板</p>
            <p className="text-sm opacity-80">查看告警统计与分析</p>
          </Link>
          <div className="bg-purple-600 hover:bg-purple-700 text-white rounded-lg shadow p-6 text-center transition cursor-pointer" onClick={() => setAutoRefreshKey(k => k + 1)}>
            <p className="text-xl font-bold">刷新数据</p>
            <p className="text-sm opacity-80">重新拉取最新数据</p>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow">
          <div className="px-4 py-3 border-b border-gray-200 flex items-center justify-between">
            <h2 className="text-lg font-bold">最新告警</h2>
            <Link to="/alerts" className="text-blue-600 hover:text-blue-800 text-sm">
              查看全部
            </Link>
          </div>
          <div className="divide-y divide-gray-100">
            {alertsData?.alerts.length ? (
              alertsData.alerts.map((alert) => <AlertRow key={alert.alert_id} alert={alert} />)
            ) : (
              <div className="px-4 py-8 text-center text-gray-500">暂无告警数据</div>
            )}
          </div>
        </div>
      </main>
    </div>
  )
}