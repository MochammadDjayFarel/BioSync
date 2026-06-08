import { Wind, Droplets, Wifi, WifiOff, Clock, Calendar, Sun, Moon, LogIn, UserCircle, RefreshCw } from 'lucide-react';
import { useState, useEffect } from 'react';

interface HeaderProps {
  mode: 'air' | 'water';
  onModeChange: (mode: 'air' | 'water') => void;
  theme: string;
  onThemeChange: (theme: string) => void;
  isAdmin: boolean;
  isOffline?: boolean;
  isPolling?: boolean;
  onLoginClick: () => void;
  onLogoutClick: () => void;
}

export default function Header({
  mode, onModeChange, theme, onThemeChange,
  isAdmin, isOffline = false, isPolling = false,
  onLoginClick, onLogoutClick
}: HeaderProps) {
  const [time, setTime] = useState(new Date());
  const isAir = mode === 'air';

  useEffect(() => {
    const timer = setInterval(() => setTime(new Date()), 1000);
    return () => clearInterval(timer);
  }, []);

  return (
    <header className="glass sticky top-0 z-50 border-b border-slate-200 dark:border-white/5 px-4 py-4 md:px-12 animate-slide-left">
      <div className="max-w-7xl mx-auto flex items-center justify-between">

        {/* Logo */}
        <div className="flex items-center gap-4 group cursor-pointer">
          <div className="relative">
            <div className={`absolute inset-0 blur-lg opacity-40 transition-all duration-700 ${isOffline ? 'bg-slate-500' : isAir ? 'bg-emerald-500' : 'bg-blue-500'}`} />
            <div className="relative w-10 h-10 md:w-12 md:h-12 rounded-2xl bg-slate-800 flex items-center justify-center text-white transition-transform duration-500 group-hover:scale-110">
              {isOffline ? <WifiOff size={22} className="opacity-60" /> : <Wifi size={24} />}
            </div>
          </div>
          <div className="flex flex-col">
            <h1 className="text-slate-900 dark:text-white font-extrabold text-xl md:text-2xl tracking-tight leading-none">
              Omni<span className={isOffline ? 'text-slate-400' : isAir ? 'text-emerald-600 dark:text-emerald-400' : 'text-blue-600 dark:text-blue-400'}>Sync</span>
            </h1>
            <p className={`text-[10px] uppercase tracking-[0.2em] font-semibold mt-1 ${isOffline ? 'text-amber-500 dark:text-amber-400' : 'text-slate-500 dark:text-white/40'}`}>
              {isOffline ? 'Server Offline' : 'Pemantauan Publik'}
            </p>
          </div>
        </div>

        {/* Mode Selector */}
        <div className="hidden md:flex items-center p-1 bg-slate-100 dark:bg-white/5 rounded-2xl border border-slate-200 dark:border-white/10 backdrop-blur-xl">
          <button
            onClick={() => onModeChange('air')}
            className={`flex items-center gap-2 px-6 py-2.5 rounded-xl text-sm font-bold transition-all duration-500 ${
              isAir
                ? 'bg-white dark:bg-white/10 text-emerald-600 dark:text-emerald-400 shadow-[0_2px_15px_rgba(52,211,153,0.15)] dark:shadow-[0_0_20px_rgba(52,211,153,0.2)] border border-slate-100 dark:border-none'
                : 'text-slate-400 dark:text-white/30 hover:text-slate-700 dark:hover:text-white/60'
            }`}
          >
            <Wind size={16} /> Kualitas Udara
          </button>
          <button
            onClick={() => onModeChange('water')}
            className={`flex items-center gap-2 px-6 py-2.5 rounded-xl text-sm font-bold transition-all duration-500 ${
              !isAir
                ? 'bg-white dark:bg-white/10 text-blue-600 dark:text-blue-400 shadow-[0_2px_15px_rgba(56,189,248,0.15)] dark:shadow-[0_0_20px_rgba(56,189,248,0.2)] border border-slate-100 dark:border-none'
                : 'text-slate-400 dark:text-white/30 hover:text-slate-700 dark:hover:text-white/60'
            }`}
          >
            <Droplets size={16} /> Kualitas Air
          </button>
        </div>

        {/* Kanan */}
        <div className="flex items-center gap-6 animate-slide-right">
          <div className="hidden lg:flex flex-col items-end gap-1">
            <div className="flex items-center gap-2 text-slate-800 dark:text-white font-mono text-sm">
              <Clock size={14} className="text-slate-400 dark:text-white/40" />
              {time.toLocaleTimeString('id-ID', { hour12: false })}
            </div>
            <div className="flex items-center gap-2 text-slate-400 dark:text-white/40 text-[10px] font-bold uppercase tracking-wider">
              <Calendar size={12} />
              {time.toLocaleDateString('id-ID', { day: '2-digit', month: 'long', year: 'numeric' })}
            </div>
          </div>

          <div className="h-10 w-[1px] bg-slate-200 dark:bg-white/10 hidden sm:block" />

          {/* Theme switcher */}
          <div className="flex items-center gap-1.5 p-1 bg-slate-200/50 dark:bg-white/5 rounded-full border border-slate-200 dark:border-white/10">
            <button onClick={() => onThemeChange('light')} title="Terang"
              className={`p-1.5 rounded-full transition-all duration-300 flex items-center justify-center ${theme === 'light' ? 'bg-white text-slate-900 shadow-[0_2px_8px_rgba(0,0,0,0.08)] border border-slate-200' : 'text-slate-400 hover:text-slate-600'}`}>
              <Sun size={14} />
            </button>
            <button onClick={() => onThemeChange('dark')} title="Gelap"
              className={`p-1.5 rounded-full transition-all duration-300 flex items-center justify-center ${theme === 'dark' ? 'bg-slate-950 text-white shadow-[0_2px_8px_rgba(255,255,255,0.1)] border border-slate-800' : 'text-slate-500 hover:text-slate-350'}`}>
              <Moon size={14} />
            </button>
          </div>

          <div className="h-10 w-[1px] bg-slate-200 dark:bg-white/10 hidden sm:block" />

          {isAdmin ? (
            <button onClick={onLogoutClick}
              className="flex items-center gap-2 px-4 py-2 bg-emerald-50 text-emerald-700 hover:bg-red-50 hover:text-red-600 dark:bg-emerald-500/10 dark:text-emerald-400 dark:hover:bg-red-500/10 dark:hover:text-red-400 rounded-full text-xs font-bold transition-all border border-emerald-200 dark:border-emerald-500/20">
              <UserCircle size={14} />
              <span className="hidden sm:inline">Admin (Keluar)</span>
            </button>
          ) : (
            <button onClick={onLoginClick}
              className="flex items-center gap-2 px-4 py-2 bg-slate-900 text-white hover:bg-slate-800 dark:bg-white/10 dark:text-white dark:hover:bg-white/20 rounded-full text-xs font-bold transition-all border border-transparent dark:border-white/10">
              <LogIn size={14} />
              <span className="hidden sm:inline">Login Admin</span>
            </button>
          )}

          <div className="h-10 w-[1px] bg-slate-200 dark:bg-white/10 hidden sm:block" />

          {/* Status indikator koneksi */}
          <div className="flex flex-col items-center gap-1">
            <div className="relative">
              {isOffline ? (
                <WifiOff size={20} className="text-amber-500 dark:text-amber-400" />
              ) : isPolling ? (
                <RefreshCw size={18} className="text-emerald-500 dark:text-emerald-400 animate-spin" />
              ) : (
                <>
                  <Wifi size={20} className="text-emerald-500 dark:text-emerald-400 animate-pulse" />
                  <div className="absolute -top-1 -right-1 w-2 h-2 bg-emerald-500 rounded-full" />
                </>
              )}
            </div>
            <span className={`text-[10px] font-bold uppercase ${isOffline ? 'text-amber-500 dark:text-amber-400' : 'text-slate-400 dark:text-white/30'}`}>
              {isOffline ? 'Offline' : isPolling ? 'Sync...' : 'Live'}
            </span>
          </div>
        </div>
      </div>
    </header>
  );
}
