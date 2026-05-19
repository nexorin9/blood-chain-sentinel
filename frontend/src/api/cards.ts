import client from './client'
import type { ConveyorCard } from '../types/coldchain'

export async function getCardByBagId(bagId: string): Promise<ConveyorCard> {
  const response = await client.get<ConveyorCard>(`/cards/${bagId}`)
  return response.data
}