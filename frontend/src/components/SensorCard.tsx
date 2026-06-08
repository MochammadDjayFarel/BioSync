import React from 'react';
import * as LucideIcons from 'lucide-react';
import { getStatus, statusConfig, type SensorDef } from '../data/api';

interface SensorCardProps {
  key?: React.Key;
  sensor: SensorDef;
  mode: 'air' | 'water';
  index: number;
  theme: string;
  isLoading?: boolean;
  isOffline?: boolean;
}

function barWidth(sensor: SensorDef): number {
  const { value, thresholds, isRange } = sensor;
  if (isRange) {
    const max = thresholds.warnMax ?? 14;
    return Math.min(100, (value / max) * 70);
  }
  const max = thresholds.warning ?? 100;
  return Math.min(100, (value / max) * 70);
}

export default function SensorCard({ sensor, mode, index, isLoading = false, isOffline = false }: SensorCardProps) {
  const isAir = mode === 'air';
  const status = isLoading ? 'safe' : getStatus(sensor);
  const config = statusConfig[status];
  const Icon = (LucideIcons as any)[sensor.icon] ?? LucideIcons.Activity;
  const accentColor = isAir ? 'text-emerald-600 dark:text-emerald-400' : 'text-blue-600 dark:text-blue-400';

  return (
    <div
      className={`glass-card rounded-[2rem] p-8 flex flex-col justify-between h-full group transition-opacity duration-500 ${isOffline ? 'opacity-50' : 'opacity-100'}`}
      style={{ animationDelay: `${index * 0.15}s` }}
    >
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div className={`p-4 rounded-2xl bg-slate-100 dark:bg-white/5 border border-slate-200/50 dark:border-white/5 transition-all duration-500 group-hover:border-slate-300 dark:group-hover:border-white/20 group-hover:bg-slate-200/50 dark:group-hover:bg-white/10 ${accentColor}`}>
            <Icon size={24} className={isLoading ? 'opacity-40' : 'animate-float'} />
          </div>

          {isLoading ? (
            <div className="h-7 w-20 rounded-full bg-slate-200 dark:bg-white/10 animate-pulse" />
          ) : (
            <div className={`flex items-center gap-2 px-4 py-1.5 rounded-full border text-[10px] font-black uppercase tracking-widest ${config.badge}`}>
              <div className={`w-1.5 h-1.5 rounded-full animate-pulse ${config.dot}`} />
              {isOffline ? 'OFFLINE' : config.label}
            </div>
          )}
        </div>

        <div>
          <div className="flex flex-col mb-1">
            <span className="text-slate-400 dark:text-white/30 text-[10px] font-bold uppercase tracking-[0.2em]">Sensor {sensor.name}</span>
            <h3 className="text-slate-900 dark:text-white text-xl font-bold tracking-tight mt-1">{sensor.label}</h3>
          </div>

          <div className="flex items-baseline gap-2 mt-4">
            {isLoading ? (
              <div className="h-14 w-32 rounded-xl bg-slate-200 dark:bg-white/10 animate-pulse" />
            ) : (
              <>
                <span className="text-5xl font-mono font-black text-slate-900 dark:text-white tracking-tighter transition-all duration-500 group-hover:scale-110 origin-left">
                  {sensor.value.toFixed(1)}
                </span>
                <span className="text-sm font-bold text-slate-400 dark:text-white/30 uppercase tracking-widest">{sensor.unit}</span>
              </>
            )}
          </div>
        </div>
      </div>

      <div className="mt-8 space-y-4">
        {/* Progress bar */}
        <div className="h-1.5 w-full bg-slate-200 dark:bg-white/5 rounded-full overflow-hidden">
          <div
            className={`h-full transition-all duration-1000 ease-out ${
              isLoading
                ? 'w-1/3 bg-slate-300 dark:bg-white/10 animate-pulse'
                : `shadow-[0_0_15px_rgba(255,255,255,0.2)] ${
                    status === 'safe' ? 'bg-emerald-500 dark:bg-emerald-400'
                    : status === 'warning' ? 'bg-amber-500 dark:bg-amber-400'
                    : 'bg-red-500 dark:bg-red-400'
                  }`
            }`}
            style={isLoading ? {} : { width: `${barWidth(sensor)}%` }}
          />
        </div>

        <div className="flex items-center justify-between">
          <span className="text-[10px] font-bold text-slate-400 dark:text-white/20 uppercase tracking-widest">{sensor.description}</span>
          <LucideIcons.BarChart size={14} className="text-slate-400 group-hover:text-slate-800 dark:text-white/20 dark:group-hover:text-white transition-colors" />
        </div>

        <div className="pt-4 border-t border-slate-200/80 dark:border-white/5 grid grid-cols-2 gap-4">
          <div className="flex flex-col">
            <span className="text-[9px] font-bold text-slate-400 dark:text-white/20 uppercase tracking-widest">Batas Aman</span>
            <span className="text-xs font-mono font-bold text-emerald-600 dark:text-emerald-400/60">
              {sensor.isRange ? `${sensor.thresholds.safeMin}–${sensor.thresholds.safeMax}` : `≤ ${sensor.thresholds.safe}`}
            </span>
          </div>
          <div className="flex flex-col">
            <span className="text-[9px] font-bold text-slate-400 dark:text-white/20 uppercase tracking-widest">Batas Bahaya</span>
            <span className="text-xs font-mono font-bold text-amber-600 dark:text-amber-400/65">
              {sensor.isRange ? `> ${sensor.thresholds.warnMax}` : `> ${sensor.thresholds.warning}`}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
