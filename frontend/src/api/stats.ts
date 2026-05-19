import client from './client'
import type { AlertStats } from '../types/coldchain'

export async function getStats(): Promise<AlertStats> {
  const response = await client.get<AlertStats>('/stats')
  return response.data
}