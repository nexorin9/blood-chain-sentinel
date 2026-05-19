import client from './client'
import type { ColdChainAlert } from '../types/coldchain'

export interface QueryParams {
  patient_id?: string
  bag_id?: string
  alert_type?: string
  severity?: string
  start_date?: string
  end_date?: string
}

export async function queryAlerts(params: QueryParams): Promise<ColdChainAlert[]> {
  const response = await client.post<ColdChainAlert[]>('/query', params)
  return response.data
}