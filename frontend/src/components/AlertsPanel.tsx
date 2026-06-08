import { Bell, AlertTriangle, CheckCircle2, Clock } from 'lucide-react';
import { Alert } from '../data/api';

interface AlertsPanelProps {
  alerts: Alert[];
}

export default function AlertsPanel({ alerts }: AlertsPanelProps) {
  return (
    <div className="glass rounded-[2rem] p-6 lg:p-8 border border-slate-200 dark:border-white/5 flex flex-col h-full min-h-[350px]">
      <div className="flex items-center justify-between mb-6">
        <div className="flex items-center gap-3">
          <div className="p-3 rounded-2xl bg-white shadow-sm border border-slate-200 dark:bg-white/5 dark:border-white/10 text-slate-800 dark:text-white">
            <Bell size={24} className="text-blue-600 dark:text-blue-400" />
          </div>
          <div>
            <h3 className="text-slate-900 dark:text-white font-bold text-xl tracking-tight">Notifikasi Sistem</h3>
            <p className="text-[10px] font-bold text-slate-500 dark:text-white/40 uppercase tracking-[0.2em] mt-0.5">
              Peringatan & Saran Tindakan
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-slate-100 dark:bg-white/5 border border-slate-200/50 dark:border-white/10">
          <div className={`w-2 h-2 rounded-full ${alerts.some(a => !a.resolved_at) ? 'bg-amber-500 animate-pulse' : 'bg-emerald-500'}`}></div>
          <span className="text-[10px] font-bold text-slate-600 dark:text-white/50 uppercase tracking-widest">{alerts.filter(a => !a.resolved_at).length} Aktif</span>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto pr-2 space-y-4 custom-scrollbar">
        {alerts.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-full text-slate-400 dark:text-white/30 text-center space-y-3 pb-8">
            <CheckCircle2 size={32} className="text-emerald-500/50" />
            <p className="text-sm font-medium">Semua sensor dalam keadaan normal. Tidak ada peringatan.</p>
          </div>
        ) : (
          alerts.map((alert) => {
            const isResolved = !!alert.resolved_at;
            const isCritical = alert.severity === 'critical';
            
            const Icon = isResolved ? CheckCircle2 : AlertTriangle;
            
            return (
              <div 
                key={alert.id}
                className={`p-4 rounded-2xl border transition-all duration-300 ${
                  isResolved 
                    ? 'bg-slate-50 dark:bg-white/5 border-slate-200 dark:border-white/10 opacity-70' 
                    : isCritical
                      ? 'bg-red-50 dark:bg-red-500/10 border-red-200 dark:border-red-500/30'
                      : 'bg-amber-50 dark:bg-amber-500/10 border-amber-200 dark:border-amber-500/30'
                }`}
              >
                <div className="flex gap-4">
                  <div className={`mt-1 flex-shrink-0 ${
                    isResolved ? 'text-emerald-500' : isCritical ? 'text-red-500' : 'text-amber-500'
                  }`}>
                    <Icon size={20} />
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center justify-between gap-2 mb-1">
                      <span className={`text-xs font-bold uppercase tracking-wider ${
                        isResolved ? 'text-slate-600 dark:text-white/60' : isCritical ? 'text-red-600 dark:text-red-400' : 'text-amber-600 dark:text-amber-400'
                      }`}>
                        {alert.sensor_type === 'mq135' ? 'Kualitas Udara (AQI)' : alert.sensor_type === 'mq7' ? 'Karbon Monoksida (CO)' : alert.sensor_type === 'ph' ? 'Kadar Asam (pH)' : alert.sensor_type}
                      </span>
                      <span className="text-[10px] font-medium text-slate-400 font-mono whitespace-nowrap">
                        {new Date(alert.created_at).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })}
                      </span>
                    </div>
                    <p className="text-slate-800 dark:text-white/90 text-sm font-medium mb-1">
                      Nilai {alert.value.toFixed(1)} melebihi batas {alert.threshold.toFixed(1)}
                    </p>
                    <p className="text-slate-600 dark:text-white/70 text-xs mb-3">
                      Saran: <span className="font-semibold">
                        {alert.sensor_type === 'mq135' ? 'Tingkatkan ventilasi ruangan' : alert.sensor_type === 'mq7' ? 'Pastikan sirkulasi udara baik & jauhkan dari sumber CO' : 'Periksa sumber air dan lakukan kalibrasi pH'}
                      </span>
                    </p>
                    {isResolved && (
                      <div className="flex items-center gap-1.5 text-[10px] text-slate-500 font-medium">
                        <Clock size={12} />
                        Diselesaikan pada {new Date(alert.resolved_at!).toLocaleTimeString('id-ID')}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
