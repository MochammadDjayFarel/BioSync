import { useState } from 'react';
import {
  AreaChart, Area, XAxis, YAxis, CartesianGrid,
  Tooltip, ResponsiveContainer,
} from 'recharts';
import { LineChart, Info, Table } from 'lucide-react';

const CustomTooltip = ({ active, payload, label, theme }: any) => {
  if (!active || !payload?.length) return null;
  return (
    <div className="glass p-5 rounded-[1.5rem] border border-slate-200 dark:border-white/10 shadow-xl backdrop-blur-2xl">
      <p className="text-slate-500 dark:text-white/40 text-[10px] font-black uppercase tracking-[0.2em] mb-3">
        Waktu: {label}
      </p>
      <div className="space-y-2">
        {payload.map((entry: any, idx: number) => (
          <div key={idx} className="flex items-center justify-between gap-6">
            <div className="flex items-center gap-3">
              <div className="w-2 h-2 rounded-full" style={{ background: entry.color }} />
              <span className="text-slate-600 dark:text-white/70 text-xs font-bold">{entry.name}</span>
            </div>
            <span className="text-slate-900 dark:text-white font-mono font-black text-sm">
              {entry.value?.toFixed(1) ?? entry.value}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
};

interface ChartSectionProps {
  mode: 'air' | 'water';
  chartData: any[];
  theme: string;
  isLoading?: boolean;
}

export default function ChartSection({ mode, chartData, theme, isLoading = false }: ChartSectionProps) {
  const isAir = mode === 'air';
  const [viewMode, setViewMode] = useState<'chart' | 'table'>('chart');

  const airSeries = [
    { dataKey: 'aqi', name: 'Kualitas Udara (AQI)', color: '#10b981', unit: 'PPM' },
    { dataKey: 'mq7', name: 'Karbon Monoksida (CO)', color: '#f59e0b', unit: 'PPM' },
  ];
  const waterSeries = [
    { dataKey: 'ph', name: 'Kadar Asam/Basa (pH)', color: '#38bdf8', unit: 'pH' },
  ];
  const series = isAir ? airSeries : waterSeries;

  const hasData = chartData && chartData.length > 0;

  return (
    <div className="glass rounded-[2rem] p-6 lg:p-8 border border-slate-200 dark:border-white/5 animate-reveal animate-delay-300 flex flex-col h-full bg-white dark:bg-transparent">

      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-center justify-between mb-8 gap-6 shrink-0">
        <div className="flex items-center gap-6">
          <div className="p-5 rounded-3xl bg-slate-100 dark:bg-white/5 border border-slate-200 dark:border-white/10 text-slate-400 dark:text-white/40">
            <LineChart size={28} className={`text-blue-600 dark:text-blue-400 ${isLoading ? 'opacity-40' : ''}`} />
          </div>
          <div>
            <div className="flex items-center gap-2 mb-1">
              <Info size={12} className={isAir ? 'text-emerald-600 dark:text-emerald-400' : 'text-blue-600 dark:text-blue-400'} />
              <span className="text-[10px] font-black uppercase tracking-[0.3em] text-slate-500 dark:text-white/40">Analisis Waktu</span>
            </div>
            <h3 className="text-2xl md:text-3xl font-bold text-slate-900 dark:text-white tracking-tight">
              Tren Riwayat Sensor
            </h3>
          </div>
        </div>

        {/* Toggle chart/table — disable saat loading */}
        <div className={`flex bg-slate-100 dark:bg-white/5 rounded-2xl p-1 border border-slate-200 dark:border-white/10 ${isLoading ? 'opacity-40 pointer-events-none' : ''}`}>
          <button
            onClick={() => setViewMode('chart')}
            className={`flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-bold transition-all ${
              viewMode === 'chart'
                ? 'bg-white dark:bg-white/10 shadow-sm text-slate-900 dark:text-white'
                : 'text-slate-500 hover:text-slate-700 dark:hover:text-white/60'
            }`}
          >
            <LineChart size={14} /> Grafik
          </button>
          <button
            onClick={() => setViewMode('table')}
            className={`flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-bold transition-all ${
              viewMode === 'table'
                ? 'bg-white dark:bg-white/10 shadow-sm text-slate-900 dark:text-white'
                : 'text-slate-500 hover:text-slate-700 dark:hover:text-white/60'
            }`}
          >
            <Table size={14} /> Tabel Data
          </button>
        </div>
      </div>

      {/* Content area — selalu h-[350px] supaya layout stabil */}
      <div className="w-full h-[350px]">
        {isLoading ? (
          // Skeleton loading — ukuran sama dengan chart
          <div className="w-full h-full rounded-2xl bg-slate-100 dark:bg-white/5 animate-pulse flex items-center justify-center">
            <div className="flex flex-col items-center gap-3 text-slate-400 dark:text-white/20">
              <LineChart size={40} className="opacity-30" />
              <span className="text-xs font-bold uppercase tracking-widest">Memuat data historis...</span>
            </div>
          </div>
        ) : !hasData ? (
          // Kosong — layout tetap terjaga
          <div className="w-full h-full flex flex-col items-center justify-center text-slate-400 dark:text-white/30">
            <LineChart size={48} className="mb-4 opacity-30" />
            <p className="text-sm font-medium">Belum ada data historis</p>
            <p className="text-xs mt-1 opacity-60">Sensor belum mengirim data ke backend</p>
          </div>
        ) : viewMode === 'chart' ? (
          // Area chart
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={chartData} margin={{ top: 0, right: 0, left: -20, bottom: 0 }}>
              <defs>
                {series.map(s => (
                  <linearGradient key={s.dataKey} id={`grad-${s.dataKey}`} x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor={s.color} stopOpacity={0.4} />
                    <stop offset="95%" stopColor={s.color} stopOpacity={0} />
                  </linearGradient>
                ))}
              </defs>
              <CartesianGrid
                strokeDasharray="3 3"
                stroke={theme === 'dark' ? 'rgba(255,255,255,0.03)' : 'rgba(15,23,42,0.05)'}
                vertical={false}
              />
              <XAxis
                dataKey="time"
                axisLine={false}
                tickLine={false}
                tick={{ fill: theme === 'dark' ? 'rgba(255,255,255,0.4)' : 'rgba(15,23,42,0.6)', fontSize: 11, fontWeight: 600 }}
                dy={20}
              />
              <YAxis
                axisLine={false}
                tickLine={false}
                tick={{ fill: theme === 'dark' ? 'rgba(255,255,255,0.4)' : 'rgba(15,23,42,0.6)', fontSize: 11, fontWeight: 600 }}
                dx={-10}
              />
              <Tooltip
                content={<CustomTooltip theme={theme} />}
                cursor={{ stroke: theme === 'dark' ? 'rgba(255,255,255,0.1)' : 'rgba(15,23,42,0.1)', strokeWidth: 1 }}
              />
              {series.map(s => (
                <Area
                  key={s.dataKey}
                  type="monotone"
                  dataKey={s.dataKey}
                  name={s.name}
                  stroke={s.color}
                  strokeWidth={3}
                  fill={`url(#grad-${s.dataKey})`}
                  animationDuration={2000}
                  animationEasing="ease-in-out"
                />
              ))}
            </AreaChart>
          </ResponsiveContainer>
        ) : (
          // Tabel data
          <div className="w-full h-full overflow-auto custom-scrollbar border border-slate-200 dark:border-white/10 rounded-2xl">
            <table className="w-full text-sm text-left">
              <thead className="text-xs uppercase bg-slate-50 dark:bg-white/5 text-slate-500 dark:text-white/50 sticky top-0 border-b border-slate-200 dark:border-white/10">
                <tr>
                  <th className="px-6 py-4">Waktu</th>
                  {series.map(s => (
                    <th key={s.dataKey} className="px-6 py-4">{s.name} ({s.unit})</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {chartData.map((row, idx) => (
                  <tr key={idx} className="border-b border-slate-100 dark:border-white/5 hover:bg-slate-50 dark:hover:bg-white/5 transition-colors">
                    <td className="px-6 py-3 font-mono text-slate-600 dark:text-white/70">{row.time}</td>
                    {series.map(s => (
                      <td key={s.dataKey} className="px-6 py-3 font-medium text-slate-900 dark:text-white">
                        {row[s.dataKey]?.toFixed(2) ?? '—'}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
