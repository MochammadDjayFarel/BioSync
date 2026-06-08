import axios from 'axios';

// Gunakan path relatif agar request melewati proxy Vite → tidak ada masalah CORS
const API_BASE_URL = '/api/v1';

export interface User {
  id: string;
  name: string;
  email: string;
  role: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface Device {
  id: string;
  device_code: string;
  name: string;
  location: string;
  is_active: boolean;
  user_id: string | null;
  user?: User;
  created_at: string;
  updated_at: string;
}

export interface SensorReading {
  id: number;
  device_id: string;
  mq7_value: number;
  mq135_value: number;
  ph_value: number;
  recorded_at: string;
  created_at: string;
}

export interface SensorDef {
  id: string;
  name: string;
  label: string;
  unit: string;
  value: number;
  thresholds: {
    safe?: number;
    warning?: number;
    safeMin?: number;
    safeMax?: number;
    warnMin?: number;
    warnMax?: number;
  };
  icon: string;
  description: string;
  isRange?: boolean;
}

// Definisi sensor default — nilai 0 sebelum ada data dari backend
const baseAirSensors: SensorDef[] = [
  {
    id: 'mq135',
    name: 'MQ-135',
    label: 'Air Quality (AQI)',
    unit: 'PPM',
    value: 0,
    thresholds: { safe: 150, warning: 300 },
    icon: 'Wind',
    description: 'General Air Quality (NH3, CO2, etc)',
  },
  {
    id: 'mq7',
    name: 'MQ-7',
    label: 'Carbon Monoxide',
    unit: 'PPM',
    value: 0,
    thresholds: { safe: 35, warning: 70 },
    icon: 'CloudOff',
    description: 'CO Gas Detection',
  },
];

const baseWaterSensors: SensorDef[] = [
  {
    id: 'ph',
    name: 'pH Meter',
    label: 'pH Level',
    unit: 'pH',
    value: 7,
    thresholds: { safeMin: 6.5, safeMax: 8.5, warnMin: 6.0, warnMax: 9.0 },
    icon: 'Droplets',
    description: 'Water Acidity / Alkalinity',
    isRange: true,
  },
];

// Ekspor fungsi untuk mendapatkan sensor default berdasarkan mode
// Dipakai App.tsx supaya UI tidak pernah kosong saat backend mati
export const getDefaultSensors = (mode: 'air' | 'water'): SensorDef[] => {
  return mode === 'air' ? [...baseAirSensors] : [...baseWaterSensors];
};

// ── Auth helpers ──────────────────────────────────────────────────────────────

const getStoredToken = (): string | null => localStorage.getItem('biosync_token');

export const decodeToken = (token: string): { role?: string; email?: string } | null => {
  try {
    const payload = token.split('.')[1];
    return JSON.parse(atob(payload));
  } catch {
    return null;
  }
};

export const isAdminToken = (): boolean => {
  const token = getStoredToken();
  if (!token) return false;
  return decodeToken(token)?.role === 'admin';
};

// Buat axios config dengan token jika tersedia
const authConfig = () => {
  const token = getStoredToken();
  return token ? { headers: { Authorization: `Bearer ${token}` } } : {};
};

// ── API fetchers ──────────────────────────────────────────────────────────────

export const loginUser = async (
  email: string,
  password: string
): Promise<{ token: string; user: User }> => {
  try {
    const res = await axios.post(`${API_BASE_URL}/auth/login`, { email, password });
    return res.data?.data;
  } catch (error: any) {
    throw new Error(
      error.response?.data?.message || 'Gagal login, periksa koneksi ke server.'
    );
  }
};

// fetchDevices: melempar error agar caller bisa tangkap dan tampilkan ke UI
export const fetchDevices = async (): Promise<Device[]> => {
  const res = await axios.get(`${API_BASE_URL}/devices`, authConfig());
  return res.data?.data ?? [];
};

export const fetchLatestReading = async (
  deviceId: string
): Promise<SensorReading | null> => {
  try {
    const res = await axios.get(
      `${API_BASE_URL}/devices/${deviceId}/readings/latest`,
      authConfig()
    );
    return res.data?.data ?? null;
  } catch {
    return null;
  }
};

export const fetchHistoricalReadings = async (
  deviceId: string
): Promise<SensorReading[]> => {
  try {
    const res = await axios.get(
      `${API_BASE_URL}/devices/${deviceId}/readings`,
      authConfig()
    );
    return res.data?.data ?? [];
  } catch {
    return [];
  }
};

// Prediction: summary adalah plain string (bukan nested object) — backend handler meratakan field ini
export interface Prediction {
  id: string;
  device_id: string;
  prediction_date: string;
  predicted_mq7: number | null;
  predicted_mq135: number | null;
  predicted_ph: number | null;
  confidence_score: number | null;
  ml_model_used: string;
  ml_status: string;
  llm_status: string;
  summary: string;
  created_at: string;
}

export const fetchLatestPrediction = async (
  deviceId: string
): Promise<Prediction | null> => {
  try {
    const res = await axios.get(
      `${API_BASE_URL}/devices/${deviceId}/predictions/latest`,
      authConfig()
    );
    return res.data?.data ?? null;
  } catch {
    return null;
  }
};

export interface Alert {
  id: string;
  device_id: string;
  sensor_type: string;
  value: number;
  threshold: number;
  severity: string;
  resolved_at: string | null;
  created_at: string;
}

export const fetchAlerts = async (deviceId: string): Promise<Alert[]> => {
  try {
    const res = await axios.get(
      `${API_BASE_URL}/devices/${deviceId}/alerts`,
      authConfig()
    );
    return res.data?.data ?? [];
  } catch {
    return [];
  }
};

// ── Data mapping helpers ──────────────────────────────────────────────────────

export const mapLatestReadingToSensors = (
  reading: SensorReading | null,
  mode: 'air' | 'water'
): SensorDef[] => {
  if (!reading) return mode === 'air' ? baseAirSensors : baseWaterSensors;

  if (mode === 'air') {
    return baseAirSensors.map((sensor) => {
      if (sensor.id === 'mq135') return { ...sensor, value: reading.mq135_value };
      if (sensor.id === 'mq7') return { ...sensor, value: reading.mq7_value };
      return sensor;
    });
  } else {
    return baseWaterSensors.map((sensor) => {
      if (sensor.id === 'ph') return { ...sensor, value: reading.ph_value };
      return sensor;
    });
  }
};

export const mapHistoricalToChartData = (
  readings: SensorReading[],
  mode: 'air' | 'water'
): any[] => {
  const sorted = [...readings].sort(
    (a, b) => new Date(a.recorded_at).getTime() - new Date(b.recorded_at).getTime()
  );

  return sorted.map((r) => {
    const timeLabel = new Date(r.recorded_at).toLocaleTimeString('id-ID', {
      hour: '2-digit',
      minute: '2-digit',
    });
    if (mode === 'air') {
      return { time: timeLabel, aqi: r.mq135_value, mq7: r.mq7_value };
    } else {
      return { time: timeLabel, ph: r.ph_value };
    }
  });
};

// ── Status helpers ────────────────────────────────────────────────────────────

export const getStatus = (sensor: SensorDef): 'safe' | 'warning' | 'danger' => {
  const { value, thresholds, isRange } = sensor;

  if (isRange) {
    const { safeMin = 0, safeMax = 14, warnMin = 0, warnMax = 14 } = thresholds;
    if (value >= safeMin && value <= safeMax) return 'safe';
    if (value >= warnMin && value <= warnMax) return 'warning';
    return 'danger';
  }

  const { safe = 0, warning = 0 } = thresholds;
  if (value <= safe) return 'safe';
  if (value <= warning) return 'warning';
  return 'danger';
};

export const getOverallStatus = (sensors: SensorDef[]): 'safe' | 'warning' | 'danger' => {
  const statuses = sensors.map(getStatus);
  if (statuses.includes('danger')) return 'danger';
  if (statuses.includes('warning')) return 'warning';
  return 'safe';
};

// ── Status UI config ──────────────────────────────────────────────────────────

export const statusConfig: Record<string, any> = {
  safe: {
    label: 'AMAN',
    sublabel: 'Kondisi sangat baik',
    color: 'emerald',
    bg: 'from-emerald-500/20 to-emerald-900/40',
    border: 'border-emerald-500/40',
    badge:
      'bg-emerald-100/80 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-350 border-emerald-300/30 dark:border-emerald-500/40',
    dot: 'bg-emerald-500 dark:bg-emerald-400',
    glow: 'shadow-emerald-500/20',
  },
  warning: {
    label: 'WASPADA',
    sublabel: 'Mulai ada indikasi pencemaran',
    color: 'amber',
    bg: 'from-amber-500/20 to-amber-900/40',
    border: 'border-amber-500/40',
    badge:
      'bg-amber-100/80 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 border-amber-300/30 dark:border-amber-500/40',
    dot: 'bg-amber-500 dark:bg-amber-400',
    glow: 'shadow-amber-500/20',
  },
  danger: {
    label: 'BAHAYA',
    sublabel: 'Level pencemaran sangat tinggi!',
    color: 'red',
    bg: 'from-red-500/20 to-red-900/40',
    border: 'border-red-500/40',
    badge:
      'bg-red-100/80 dark:bg-red-500/20 text-red-700 dark:text-red-300 border-red-300/30 dark:border-red-500/40',
    dot: 'bg-red-500 dark:bg-red-400',
    glow: 'shadow-red-500/20',
  },
};
