import client from './client'
import type { ColdChainAlert } from '../types/coldchain'

export interface AlertQueryParams {
  alert_type?: string
  severity?: string
  bag_id?: string
  start_date?: string
  end_date?: string
  limit?: number
  offset?: number
}

export interface AlertsResponse {
  alerts: ColdChainAlert[]
  total: number
}

export async function getAlerts(params?: AlertQueryParams): Promise<AlertsResponse> {
  const response = await client.get<AlertsResponse>('/alerts', { params })
  return response.data
}

export async function getAlertById(id: string): Promise<ColdChainAlert> {
  const response = await client.get<ColdChainAlert>(`/alerts/${id}`)
  return response.data
}