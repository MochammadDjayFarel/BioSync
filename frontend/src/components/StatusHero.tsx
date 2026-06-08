import { ShieldCheck, ShieldAlert, ShieldOff, ArrowUpRight, Zap } from 'lucide-react';
import { statusConfig, getOverallStatus, getStatus, type SensorDef } from '../data/api';

interface StatusHeroProps {
  mode: 'air' | 'water';
  sensors: SensorDef[];
  theme: string;
  isLoading?: boolean;
}

function miniBarWidth(s: SensorDef): number {
  if (s.isRange) {
    const max = s.thresholds.warnMax ?? 14;
    return Math.min(100, (s.value / max) * 60);
  }
  const max = s.thresholds.warning ?? 100;
  return Math.min(100, (s.value / max) * 60);
}

export default function StatusHero({ mode, sensors, isLoading = false }: StatusHeroProps) {
  const isAir = mode === 'air';
  const overall = getOverallStatus(sensors);
  const config = statusConfig[overall];
  const ShieldIcon = overall === 'safe' ? ShieldCheck : overall === 'warning' ? ShieldAlert : ShieldOff;

  return (
    <div className="relative overflow-hidden rounded-[2.5rem] border border-slate-200 dark:border-white/10 p-8 md:p-12 animate-reveal shimmer shadow-2xl">
      <div className="absolute inset-0 transition-all duration-1000 mesh-bg opacity-40" />
      <div className={`absolute top-0 right-0 w-[40rem] h-[40rem] blur-[100px] opacity-15 dark:opacity-20 transition-all duration-1000 ${
        overall === 'safe' ? 'bg-emerald-500' : overall === 'warning' ? 'bg-amber-500' : 'bg-red-500'
      }`} />

      <div className="relative z-10 flex flex-col lg:flex-row lg:items-center justify-between gap-12">
        {/* Kiri — status */}
        <div className="flex-1 space-y-6">
          <div className="flex items-center gap-4">
            <div className={`p-4 rounded-3xl backdrop-blur-2xl border transition-all duration-700 ${
              overall === 'safe' ? 'bg-emerald-500/10 border-emerald-500/20 text-emerald-600 dark:text-emerald-400'
              : overall === 'warning' ? 'bg-amber-500/10 border-amber-500/20 text-amber-600 dark:text-amber-400'
              : 'bg-red-500/10 border-red-500/20 text-red-600 dark:text-red-400'
            } ${isLoading ? 'opacity-40' : ''}`}>
              <ShieldIcon size={40} className="animate-float" />
            </div>
            <div>
              <div className="flex items-center gap-2 mb-1">
                <Zap size={14} className={
                  overall === 'safe' ? 'text-emerald-600 dark:text-emerald-400'
                  : overall === 'warning' ? 'text-amber-600 dark:text-amber-400'
                  : 'text-red-600 dark:text-red-400'
                } />
                <span className="text-[10px] font-black uppercase tracking-[0.3em] text-slate-500 dark:text-white/40">System Diagnostics</span>
              </div>
              {isLoading ? (
                <div className="h-14 w-48 rounded-2xl bg-slate-200 dark:bg-white/10 animate-pulse" />
              ) : (
                <h2 className="text-4xl md:text-6xl font-extrabold text-slate-900 dark:text-white tracking-tight flex items-center gap-4">
                  {config.label}
                  <div className={`w-3 h-3 rounded-full animate-pulse ${
                    overall === 'safe' ? 'bg-emerald-500 dark:bg-emerald-400'
                    : overall === 'warning' ? 'bg-amber-500 dark:bg-amber-400'
                    : 'bg-red-500 dark:bg-red-400'
                  }`} />
                </h2>
              )}
            </div>
          </div>

          {isLoading ? (
            <div className="space-y-2">
              <div className="h-4 w-80 rounded-full bg-slate-200 dark:bg-white/10 animate-pulse" />
              <div className="h-4 w-64 rounded-full bg-slate-200 dark:bg-white/10 animate-pulse" />
            </div>
          ) : (
            <p className="text-slate-600 dark:text-white/50 text-lg md:text-xl font-medium max-w-xl leading-relaxed">
              {isAir ? 'Integritas kualitas udara' : 'Integritas kualitas air'} saat ini beroperasi dalam status{' '}
              <span className="text-slate-900 dark:text-white font-bold">{config.sublabel}</span>.
              Fluktuasi nilai adalah hal yang wajar karena dinamika lingkungan.
            </p>
          )}

          <div className="flex flex-wrap gap-4 pt-2">
            <button
              onClick={() => alert('Dokumen Protokol SOP Pemantauan sedang dimuat...')}
              className="flex items-center gap-2 px-6 py-3 rounded-full bg-slate-900 text-white hover:bg-slate-800 dark:bg-white dark:text-black dark:hover:bg-slate-100 font-bold text-sm transition-all shadow-md active:scale-95"
            >
              Panduan Protokol <ArrowUpRight size={16} />
            </button>
            <div className="flex items-center gap-3 px-6 py-3 rounded-full border border-slate-200 dark:border-white/10 bg-slate-100/80 dark:bg-white/5 backdrop-blur-xl">
              <div className={`w-2 h-2 rounded-full ${isLoading ? 'bg-slate-400 dark:bg-white/20 animate-pulse' : 'bg-emerald-500 dark:bg-emerald-400'}`} />
              <span className="text-slate-600 dark:text-white/60 font-bold text-sm tracking-wide">
                {isLoading ? 'Menghubungkan...' : 'AI Analysis Active'}
              </span>
            </div>
          </div>
        </div>

        {/* Kanan — mini cards sensor */}
        <div className="grid grid-cols-2 gap-4">
          {sensors.map((s, i) => {
            const sStatus = getStatus(s);
            return (
              <div key={s.id}
                className="glass rounded-3xl p-6 min-w-[140px] border border-slate-200 dark:border-white/5 animate-scale"
                style={{ animationDelay: `${i * 0.1}s` }}
              >
                <p className="text-slate-400 dark:text-white/30 text-[10px] font-bold uppercase tracking-widest mb-2">{s.name}</p>
                {isLoading ? (
                  <div className="h-9 w-20 rounded-xl bg-slate-200 dark:bg-white/10 animate-pulse mb-3" />
                ) : (
                  <div className="flex items-baseline gap-1 mb-3">
                    <span className="text-3xl font-mono font-bold text-slate-900 dark:text-white tracking-tighter">
                      {s.value.toFixed(1)}
                    </span>
                    <span className="text-xs font-bold text-slate-400 dark:text-white/30">{s.unit}</span>
                  </div>
                )}
                <div className="h-1 w-full rounded-full bg-slate-200 dark:bg-white/5 overflow-hidden">
                  <div
                    className={`h-full transition-all duration-1000 ${
                      isLoading ? 'bg-slate-300 dark:bg-white/10 animate-pulse w-1/2'
                      : sStatus === 'safe' ? 'bg-emerald-500 dark:bg-emerald-400'
                      : sStatus === 'warning' ? 'bg-amber-500 dark:bg-amber-400'
                      : 'bg-red-500 dark:bg-red-400'
                    }`}
                    style={isLoading ? {} : { width: `${miniBarWidth(s)}%` }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
