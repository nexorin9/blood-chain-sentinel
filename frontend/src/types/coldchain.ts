export interface TemperatureRecord {
  bag_id: string
  timestamp: string
  temp_c: number
  location: string
}

export interface BloodProduct {
  bag_id: string
  blood_type: string
  rh_factor: string
  component_type: string
  expiry_time: string
  storage_temp_min: number
  storage_temp_max: number
  collection_time: string
  donor_id: string
}

export interface TransfusionExecution {
  bag_id: string
  patient_id: string
  patient_name?: string
  nurse_id: string
  dept_code: string
  dept_name: string
  start_time: string
  end_time?: string
  status: 'pending' | 'running' | 'completed' | 'cancelled'
  location: string
  doctor_id?: string
  order_no?: string
}

export interface AnomalyPeriod {
  start_time: string
  end_time: string
  temp_c: number
  location: string
  threshold_min: number
  threshold_max: number
}

export interface ColdChainAlert {
  alert_id: string
  bag_id: string
  alert_type: 'chain_break' | 'temperature_anomaly' | 'undelivered'
  severity: 'critical' | 'warning' | 'info'
  triggered_at: string
  details: {
    break_node?: 'blood_bank' | 'transport' | 'ward'
    anomaly_periods?: AnomalyPeriod[]
    undelivered_hours?: number
  }
  raw_data?: Record<string, unknown>
  resolved: boolean
  resolved_at?: string
}

export interface ConveyorCard {
  bag_id: string
  blood_type: string
  component_type: string
  patient_id: string
  patient_name?: string
  department: string
  outbound_time?: string
  transfusion_time?: string
  anomaly_periods: AnomalyPeriod[]
  break_node?: string
  responsibility: string
  suggestion: string
  status: string
  generated_at: string
}

export interface AlertStats {
  total: number
  critical: number
  chain_break: number
  undelivered: number
  by_type: Record<string, number>
  by_severity: Record<string, number>
  by_department: Record<string, number>
  daily_trend: Array<{ date: string; count: number }>
}