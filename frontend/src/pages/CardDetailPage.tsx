import { useParams, Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getCardByBagId } from '../api/cards'
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, ReferenceLine } from 'recharts'
import type { AnomalyPeriod } from '../types/coldchain'

function TemperatureChart({ data }: { data: Array<{ time: string; temp: number }> }) {
  return (
    <div className="h-64">
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="time" tick={{ fontSize: 12 }} />
          <YAxis domain={['dataMin - 5', 'dataMax + 5']} tick={{ fontSize: 12 }} />
          <Tooltip />
          <ReferenceLine y={2} stroke="blue" strokeDasharray="3 3" label={{ value: '下限 2°C', position: 'left', fontSize: 10 }} />
          <ReferenceLine y={6} stroke="blue" strokeDasharray="3 3" label={{ value: '上限 6°C', position: 'left', fontSize: 10 }} />
          <Line type="monotone" dataKey="temp" stroke="#2563eb" strokeWidth={2} dot={{ r: 3 }} />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}

function AnomalyPeriodCard({ period, index }: { period: AnomalyPeriod; index: number }) {
  const duration = new Date(period.end_time).getTime() - new Date(period.start_time).getTime()
  const hours = Math.floor(duration / 3600000)
  const minutes = Math.floor((duration % 3600000) / 60000)

  return (
    <div className="border rounded-lg p-4 bg-red-50">
      <div className="flex items-center justify-between mb-2">
        <span className="font-medium">异常时段 {index + 1}</span>
        <span className="text-red-600 font-bold">{period.temp_c}°C</span>
      </div>
      <div className="text-sm text-gray-600 space-y-1">
        <p>开始时间: {new Date(period.start_time).toLocaleString('zh-CN')}</p>
        <p>结束时间: {new Date(period.end_time).toLocaleString('zh-CN')}</p>
        <p>持续时长: {hours > 0 ? `${hours}小时` : ''}{minutes}分钟</p>
        <p>异常位置: {period.location}</p>
        <p>正常范围: {period.threshold_min}°C ~ {period.threshold_max}°C</p>
      </div>
    </div>
  )
}

export default function CardDetailPage() {
  const { bagId } = useParams<{ bagId: string }>()

  const { data: card, isLoading, error } = useQuery({
    queryKey: ['card', bagId],
    queryFn: () => getCardByBagId(bagId!),
    enabled: !!bagId,
  })

  if (isLoading) return <div className="text-center py-8">加载中...</div>
  if (error) return <div className="text-center py-8 text-red-600">加载失败: {String(error)}</div>
  if (!card) return <div className="text-center py-8 text-gray-500">未找到传导卡</div>

  const chartData = card.anomaly_periods?.map((p) => ({
    time: new Date(p.start_time).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' }),
    temp: p.temp_c,
  })) || []

  const nodeLabels: Record<string, string> = {
    blood_bank: '血库',
    transport: '运输',
    ward: '病区',
  }

  const nodeColors: Record<string, string> = {
    blood_bank: 'bg-red-100 text-red-800',
    transport: 'bg-orange-100 text-orange-800',
    ward: 'bg-purple-100 text-purple-800',
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 py-4 flex items-center gap-4">
          <Link to="/alerts" className="text-blue-600 hover:text-blue-800">← 返回列表</Link>
          <h1 className="text-2xl font-bold text-gray-900">冷链传导卡</h1>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-6">
        <div className="bg-white rounded-lg shadow mb-6">
          <div className="px-6 py-4 border-b">
            <div className="flex items-center justify-between">
              <div>
                <h2 className="text-xl font-bold">血袋编号: {card.bag_id}</h2>
                <p className="text-gray-600">{card.blood_type} · {card.component_type}</p>
              </div>
              {card.break_node && (
                <span className={`px-3 py-1 rounded-full text-sm ${nodeColors[card.break_node] || 'bg-gray-100'}`}>
                  断裂节点: {nodeLabels[card.break_node] || card.break_node}
                </span>
              )}
            </div>
          </div>

          <div className="px-6 py-4 grid grid-cols-2 gap-4">
            <div>
              <p className="text-sm text-gray-500">患者ID</p>
              <p className="font-mono">{card.patient_id}</p>
            </div>
            {card.patient_name && (
              <div>
                <p className="text-sm text-gray-500">患者姓名</p>
                <p>{card.patient_name}</p>
              </div>
            )}
            <div>
              <p className="text-sm text-gray-500">科室</p>
              <p>{card.department}</p>
            </div>
            {card.outbound_time && (
              <div>
                <p className="text-sm text-gray-500">出库时间</p>
                <p>{new Date(card.outbound_time).toLocaleString('zh-CN')}</p>
              </div>
            )}
            {card.transfusion_time && (
              <div>
                <p className="text-sm text-gray-500">输注时间</p>
                <p>{new Date(card.transfusion_time).toLocaleString('zh-CN')}</p>
              </div>
            )}
          </div>
        </div>

        {card.anomaly_periods && card.anomaly_periods.length > 0 && (
          <>
            <div className="bg-white rounded-lg shadow mb-6 p-6">
              <h3 className="text-lg font-bold mb-4">温度时序图</h3>
              <TemperatureChart data={chartData} />
            </div>

            <div className="bg-white rounded-lg shadow mb-6">
              <div className="px-6 py-4 border-b">
                <h3 className="text-lg font-bold">异常温度时段</h3>
              </div>
              <div className="p-6 grid grid-cols-1 md:grid-cols-2 gap-4">
                {card.anomaly_periods.map((period, i) => (
                  <AnomalyPeriodCard key={i} period={period} index={i} />
                ))}
              </div>
            </div>
          </>
        )}

        <div className="bg-white rounded-lg shadow mb-6">
          <div className="px-6 py-4 border-b">
            <h3 className="text-lg font-bold">责任分析</h3>
          </div>
          <div className="px-6 py-4">
            <div className="mb-4">
              <p className="text-sm text-gray-500 mb-1">责任节点</p>
              <p className="font-medium">{card.responsibility || '待定'}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500 mb-1">处理建议</p>
              <p className="bg-blue-50 border border-blue-200 rounded p-3 text-sm">{card.suggestion}</p>
            </div>
          </div>
        </div>

        <div className="text-center">
          <Link to="/alerts" className="inline-block px-6 py-2 bg-gray-600 hover:bg-gray-700 text-white rounded">
            返回告警列表
          </Link>
        </div>
      </main>
    </div>
  )
}