import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getAlerts } from '../api/alerts'
import type { ColdChainAlert } from '../types/coldchain'

type SeverityFilter = '' | 'critical' | 'warning' | 'info'
type TypeFilter = '' | 'chain_break' | 'temperature_anomaly' | 'undelivered'
type TimeFilter = 'today' | '7days' | '30days' | 'all'

function SeverityBadge({ severity }: { severity: ColdChainAlert['severity'] }) {
  const config = {
    critical: { label: '严重', class: 'bg-red-100 text-red-800' },
    warning: { label: '警告', class: 'bg-orange-100 text-orange-800' },
    info: { label: '提示', class: 'bg-blue-100 text-blue-800' },
  }
  const { label, class: className } = config[severity]
  return <span className={`px-2 py-0.5 rounded text-xs ${className}`}>{label}</span>
}

function TypeBadge({ type }: { type: ColdChainAlert['alert_type'] }) {
  const config = {
    chain_break: { label: '断裂', class: 'bg-purple-100 text-purple-800' },
    temperature_anomaly: { label: '温度异常', class: 'bg-yellow-100 text-yellow-800' },
    undelivered: { label: '积压', class: 'bg-gray-100 text-gray-800' },
  }
  const { label, class: className } = config[type]
  return <span className={`px-2 py-0.5 rounded text-xs ${className}`}>{label}</span>
}

function getDateFilterRange(filter: TimeFilter): { start_date?: string } {
  if (filter === 'all') return {}
  const now = new Date()
  const start = new Date(now)
  if (filter === 'today') {
    start.setHours(0, 0, 0, 0)
  } else if (filter === '7days') {
    start.setDate(start.getDate() - 7)
  } else if (filter === '30days') {
    start.setDate(start.getDate() - 30)
  }
  return { start_date: start.toISOString().split('T')[0] }
}

export default function AlertsPage() {
  const [severity, setSeverity] = useState<SeverityFilter>('')
  const [alertType, setAlertType] = useState<TypeFilter>('')
  const [timeFilter, setTimeFilter] = useState<TimeFilter>('7days')
  const [page, setPage] = useState(0)
  const pageSize = 20

  const { data, isLoading, error } = useQuery({
    queryKey: ['alerts', severity, alertType, timeFilter, page],
    queryFn: () =>
      getAlerts({
        severity: severity || undefined,
        alert_type: alertType || undefined,
        limit: pageSize,
        offset: page * pageSize,
        ...getDateFilterRange(timeFilter),
      }),
  })

  const totalPages = data ? Math.ceil(data.total / pageSize) : 0

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 py-4 flex items-center gap-4">
          <Link to="/" className="text-blue-600 hover:text-blue-800">← 返回</Link>
          <h1 className="text-2xl font-bold text-gray-900">告警列表</h1>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-6">
        <div className="bg-white rounded-lg shadow mb-4 p-4 flex flex-wrap gap-4">
          <div>
            <label className="block text-sm text-gray-600 mb-1">严重度</label>
            <select
              value={severity}
              onChange={(e) => { setSeverity(e.target.value as SeverityFilter); setPage(0) }}
              className="border rounded px-3 py-1.5"
            >
              <option value="">全部</option>
              <option value="critical">严重</option>
              <option value="warning">警告</option>
              <option value="info">提示</option>
            </select>
          </div>

          <div>
            <label className="block text-sm text-gray-600 mb-1">告警类型</label>
            <select
              value={alertType}
              onChange={(e) => { setAlertType(e.target.value as TypeFilter); setPage(0) }}
              className="border rounded px-3 py-1.5"
            >
              <option value="">全部</option>
              <option value="chain_break">断裂</option>
              <option value="temperature_anomaly">温度异常</option>
              <option value="undelivered">积压</option>
            </select>
          </div>

          <div>
            <label className="block text-sm text-gray-600 mb-1">时间范围</label>
            <select
              value={timeFilter}
              onChange={(e) => { setTimeFilter(e.target.value as TimeFilter); setPage(0) }}
              className="border rounded px-3 py-1.5"
            >
              <option value="today">今日</option>
              <option value="7days">近7天</option>
              <option value="30days">近30天</option>
              <option value="all">全部</option>
            </select>
          </div>
        </div>

        {isLoading && <div className="text-center py-8 text-gray-500">加载中...</div>}
        {error && <div className="text-center py-8 text-red-600">加载失败: {String(error)}</div>}

        {!isLoading && !error && (
          <>
            <div className="bg-white rounded-lg shadow overflow-hidden">
              <table className="w-full">
                <thead className="bg-gray-50">
                  <tr>
                    <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">血袋编号</th>
                    <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">严重度</th>
                    <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">类型</th>
                    <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">触发时间</th>
                    <th className="px-4 py-3 text-left text-sm font-medium text-gray-600">操作</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-100">
                  {data?.alerts.map((alert) => (
                    <tr key={alert.alert_id} className="hover:bg-gray-50">
                      <td className="px-4 py-3 font-mono text-sm">{alert.bag_id}</td>
                      <td className="px-4 py-3"><SeverityBadge severity={alert.severity} /></td>
                      <td className="px-4 py-3"><TypeBadge type={alert.alert_type} /></td>
                      <td className="px-4 py-3 text-sm text-gray-600">
                        {new Date(alert.triggered_at).toLocaleString('zh-CN')}
                      </td>
                      <td className="px-4 py-3">
                        <Link to={`/cards/${alert.bag_id}`} className="text-blue-600 hover:text-blue-800 text-sm">
                          查看详情
                        </Link>
                      </td>
                    </tr>
                  ))}
                  {data?.alerts.length === 0 && (
                    <tr>
                      <td colSpan={5} className="px-4 py-8 text-center text-gray-500">暂无告警数据</td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>

            {totalPages > 1 && (
              <div className="mt-4 flex justify-center gap-2">
                <button
                  onClick={() => setPage((p) => Math.max(0, p - 1))}
                  disabled={page === 0}
                  className="px-3 py-1 border rounded disabled:opacity-50"
                >
                  上一页
                </button>
                <span className="px-3 py-1">
                  第 {page + 1} / {totalPages} 页，共 {data?.total || 0} 条
                </span>
                <button
                  onClick={() => setPage((p) => Math.min(totalPages - 1, p + 1))}
                  disabled={page >= totalPages - 1}
                  className="px-3 py-1 border rounded disabled:opacity-50"
                >
                  下一页
                </button>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  )
}