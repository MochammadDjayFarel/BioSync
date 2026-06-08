import { useState, useEffect, useCallback, useRef } from 'react';
import Header from './components/Header';
import StatusHero from './components/StatusHero';
import SensorCard from './components/SensorCard';
import ChartSection from './components/ChartSection';
import AIPredictionCard from './components/AIPredictionCard';
import AlertsPanel from './components/AlertsPanel';
import {
  fetchDevices,
  fetchLatestReading,
  fetchHistoricalReadings,
  fetchLatestPrediction,
  fetchAlerts,
  loginUser,
  mapLatestReadingToSensors,
  mapHistoricalToChartData,
  getDefaultSensors,
  type Device,
  type SensorDef,
  type Prediction,
  type Alert,
} from './data/api';
import {
  Heart,
  Activity,
  Globe,
  Shield,
  Cpu,
  Wifi,
  WifiOff,
  X,
  LogIn,
  RefreshCw,
} from 'lucide-react';

export default function App() {
  const [mode, setMode] = useState<'air' | 'water'>('air');
  const [theme, setTheme] = useState<string>(
    () => localStorage.getItem('theme') ?? 'dark'
  );

  // Data state — sensors SELALU punya default value supaya layout gak rusak
  const [devices, setDevices] = useState<Device[]>([]);
  const [activeDevice, setActiveDevice] = useState<Device | null>(null);
  const [sensors, setSensors] = useState<SensorDef[]>(() => getDefaultSensors('air'));
  const [chartData, setChartData] = useState<any[]>([]);
  const [aiPrediction, setAiPrediction] = useState<Prediction | null>(null);
  const [alerts, setAlerts] = useState<Alert[]>([]);

  // Status koneksi backend
  const [isLoading, setIsLoading] = useState(true);
  const [isOffline, setIsOffline] = useState(false);
  const [isPolling, setIsPolling] = useState(false);
  const lastDataRef = useRef<{ sensors: SensorDef[]; chartData: any[] } | null>(null);

  // Auth state
  const [isAdmin, setIsAdmin] = useState<boolean>(
    () => !!localStorage.getItem('biosync_token')
  );
  const [authVersion, setAuthVersion] = useState(0);
  const [showLoginModal, setShowLoginModal] = useState(false);
  const [loginEmail, setLoginEmail] = useState('');
  const [loginPassword, setLoginPassword] = useState('');
  const [loginError, setLoginError] = useState('');
  const [isLoggingIn, setIsLoggingIn] = useState(false);

  const isAir = mode === 'air';

  // Sync tema ke <html>
  useEffect(() => {
    const root = document.documentElement;
    root.classList.toggle('dark', theme === 'dark');
    root.classList.toggle('light', theme !== 'dark');
    localStorage.setItem('theme', theme);
  }, [theme]);

  // Saat mode berubah, update sensors ke default mode baru
  // tapi pertahankan nilai lama kalau ada
  useEffect(() => {
    setSensors(prev => {
      // Kalau sensors masih default (value 0 / 7), update ke default mode baru
      const isDefault = prev.every(s => s.value === 0 || s.value === 7);
      if (isDefault) return getDefaultSensors(mode);
      return prev;
    });
  }, [mode]);

  // Load device list
  useEffect(() => {
    let cancelled = false;

    const initializeData = async () => {
      setIsLoading(true);
      try {
        const devicesData = await fetchDevices();
        if (cancelled) return;
        setDevices(devicesData);
        setIsOffline(false);
        if (devicesData.length > 0) {
          const target = devicesData.find((d) => d.is_active) ?? devicesData[0];
          setActiveDevice(target);
        } else {
          setActiveDevice(null);
          // Gak ada device = tetap tampilkan layout dengan sensor default
          setSensors(getDefaultSensors(mode));
        }
      } catch {
        if (cancelled) return;
        // Backend mati — set offline tapi JANGAN hapus data / sensors yang ada
        setIsOffline(true);
        setActiveDevice(null);
        // Kalau ada data lama tersimpan, pakai itu. Kalau tidak, pakai default.
        if (lastDataRef.current) {
          setSensors(lastDataRef.current.sensors);
          setChartData(lastDataRef.current.chartData);
        } else {
          setSensors(getDefaultSensors(mode));
        }
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    };

    initializeData();
    return () => { cancelled = true; };
  }, [mode, authVersion]);

  // Polling data sensor tiap 15 detik
  const pullData = useCallback(async () => {
    if (!activeDevice) return;
    setIsPolling(true);
    try {
      const [latest, history, prediction, alertsData] = await Promise.all([
        fetchLatestReading(activeDevice.id),
        fetchHistoricalReadings(activeDevice.id),
        fetchLatestPrediction(activeDevice.id),
        fetchAlerts(activeDevice.id),
      ]);

      const newSensors = mapLatestReadingToSensors(latest, mode);
      const newChartData = mapHistoricalToChartData(history, mode);

      setSensors(newSensors);
      setChartData(newChartData);
      setAiPrediction(prediction);
      setAlerts(alertsData);
      setIsOffline(false);

      // Simpan data terakhir yang berhasil
      lastDataRef.current = { sensors: newSensors, chartData: newChartData };
    } catch {
      // Polling gagal = backend mungkin mati sementara
      // Jangan ubah tampilan, biarkan data lama tetap terlihat
      setIsOffline(true);
    } finally {
      setIsPolling(false);
    }
  }, [activeDevice, mode]);

  useEffect(() => {
    if (!activeDevice) return;
    pullData();
    const interval = setInterval(pullData, 15_000);
    return () => clearInterval(interval);
  }, [activeDevice, mode, authVersion, pullData]);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoggingIn(true);
    setLoginError('');
    try {
      const res = await loginUser(loginEmail, loginPassword);
      if (res.user.role !== 'admin') {
        setLoginError('Akses ditolak. Membutuhkan peran Admin.');
        return;
      }
      localStorage.setItem('biosync_token', res.token);
      setIsAdmin(true);
      setShowLoginModal(false);
      setLoginEmail('');
      setLoginPassword('');
      setAuthVersion((v) => v + 1);
    } catch (err: any) {
      setLoginError(err.message ?? 'Login gagal.');
    } finally {
      setIsLoggingIn(false);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('biosync_token');
    setIsAdmin(false);
    setAuthVersion((v) => v + 1);
  };

  const handleRetry = () => {
    setAuthVersion((v) => v + 1);
  };

  return (
    <div className="min-h-screen mesh-bg selection:bg-emerald-500/30 selection:text-emerald-850 dark:selection:text-emerald-200">
      <Header
        mode={mode}
        onModeChange={setMode}
        theme={theme}
        onThemeChange={setTheme}
        isAdmin={isAdmin}
        isOffline={isOffline}
        isPolling={isPolling}
        onLoginClick={() => setShowLoginModal(true)}
        onLogoutClick={handleLogout}
      />

      {/* Banner offline — tidak merusak layout, hanya info di atas */}
      {isOffline && (
        <div className="max-w-7xl mx-auto px-4 md:px-12 pt-4">
          <div className="flex items-center gap-3 bg-amber-50 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/30 rounded-2xl px-5 py-3 text-sm text-amber-700 dark:text-amber-400 font-medium">
            <WifiOff size={16} className="shrink-0" />
            <span className="flex-1">
              {lastDataRef.current
                ? 'Koneksi backend terputus — menampilkan data terakhir yang tersimpan.'
                : 'Server backend tidak dapat dijangkau. Pastikan backend berjalan di port 8080.'}
            </span>
            <button
              onClick={handleRetry}
              className="flex items-center gap-1.5 text-amber-600 dark:text-amber-300 hover:text-amber-800 dark:hover:text-amber-100 transition-colors text-xs font-bold shrink-0"
            >
              <RefreshCw size={13} />
              Coba Lagi
            </button>
            <button
              onClick={() => setIsOffline(false)}
              className="text-amber-400 hover:text-amber-600 dark:hover:text-amber-200 transition-colors ml-1"
            >
              <X size={15} />
            </button>
          </div>
        </div>
      )}

      <main className="max-w-7xl mx-auto px-4 md:px-12 py-12 space-y-12">

        {/* Device selector */}
        <div className="flex flex-col sm:flex-row items-start sm:items-center gap-2 justify-end mb-[-2rem] z-20 relative text-xs font-mono text-slate-500">
          {devices.length > 0 ? (
            <>
              <span>Lokasi Pemantauan:</span>
              <div className="relative">
                <select
                  className="bg-slate-100 dark:bg-white/5 font-bold text-slate-800 dark:text-slate-300 outline-none border border-slate-200 dark:border-white/10 rounded-lg px-3 py-1.5 cursor-pointer appearance-none pr-8 hover:bg-slate-200 dark:hover:bg-white/10 transition-colors"
                  value={activeDevice?.id ?? ''}
                  onChange={(e) => {
                    const found = devices.find((d) => d.id === e.target.value);
                    if (found) setActiveDevice(found);
                  }}
                >
                  {devices.map((d) => (
                    <option
                      key={d.id}
                      value={d.id}
                      className="bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white"
                    >
                      {d.location} ({d.device_code}){!d.is_active ? ' (Nonaktif)' : ''}
                    </option>
                  ))}
                </select>
                <div className="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2">
                  <svg className="w-4 h-4 text-slate-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M19 9l-7 7-7-7" />
                  </svg>
                </div>
              </div>
            </>
          ) : !isLoading ? (
            <span className="text-slate-400 dark:text-white/30 italic">
              {isOffline ? 'Offline — tidak ada device' : 'Belum ada device terdaftar'}
            </span>
          ) : (
            <div className="h-8 w-48 rounded-lg bg-slate-200 dark:bg-white/10 animate-pulse" />
          )}
        </div>

        {/* Status Hero — selalu render, pakai data default kalau belum ada */}
        <StatusHero mode={mode} sensors={sensors} theme={theme} isLoading={isLoading} />

        {/* Sensor Cards */}
        <div className="space-y-8">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className={`p-2.5 rounded-xl bg-slate-100 dark:bg-white/5 border border-slate-200 dark:border-white/10 ${isAir ? 'text-emerald-600 dark:text-emerald-400' : 'text-blue-600 dark:text-blue-400'}`}>
                <Activity size={20} />
              </div>
              <div>
                <h2 className="text-slate-900 dark:text-white font-black text-xl tracking-tight uppercase">
                  Status Saat Ini
                </h2>
                <p className="text-slate-400 dark:text-white/30 text-[10px] font-bold uppercase tracking-[0.2em]">
                  {isLoading ? 'Memuat data...' : isOffline && !lastDataRef.current ? 'Server offline' : 'Pembaruan Data Langsung'}
                </p>
              </div>
            </div>
            <div className="hidden sm:flex items-center gap-2 px-4 py-2 rounded-full border border-slate-200 dark:border-white/5 bg-slate-100 dark:bg-white/5 text-[10px] font-bold text-slate-500 dark:text-white/40 uppercase tracking-widest">
              <Globe size={12} className={isOffline ? 'opacity-30' : 'animate-spin-slow'} />
              {isOffline ? 'Offline' : 'Sesuai Standar Lingkungan'}
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8 stagger-container">
            {sensors.map((sensor, idx) => (
              <SensorCard
                key={sensor.id}
                sensor={sensor}
                mode={mode}
                index={idx}
                theme={theme}
                isLoading={isLoading}
                isOffline={isOffline && !lastDataRef.current}
              />
            ))}
          </div>
        </div>

        {/* Chart + Alerts */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8 mb-8">
          <div className="lg:col-span-2 flex flex-col">
            <ChartSection mode={mode} chartData={chartData} theme={theme} isLoading={isLoading} />
          </div>
          <div className="lg:col-span-1 flex flex-col">
            <AlertsPanel alerts={alerts} />
          </div>
        </div>

        {/* AI Prediction */}
        <div className="mb-12">
          <AIPredictionCard prediction={aiPrediction} mode={mode} />
        </div>

        {/* Admin panel */}
        {isAdmin && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 animate-reveal outline-dashed outline-2 outline-slate-200 dark:outline-white/10 rounded-[2rem] p-4 relative">
            <div className="absolute -top-3 left-8 bg-slate-100 dark:bg-slate-900 px-3 text-xs font-bold text-slate-400 dark:text-white/30 tracking-widest uppercase">
              Diagnostik Alat (Khusus Admin)
            </div>

            <div className="glass rounded-[1.5rem] p-8 border border-slate-200 dark:border-white/5 group hover:border-slate-350 dark:hover:border-white/20 transition-all mt-4">
              <div className="flex items-center gap-4 mb-8">
                <div className="p-3 rounded-2xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
                  <Shield size={24} />
                </div>
                <h3 className="text-slate-900 dark:text-white font-black text-xl tracking-tight">Integritas Sistem</h3>
              </div>
              <div className="grid grid-cols-2 gap-6">
                <div className="space-y-1">
                  <p className="text-slate-400 dark:text-white/30 text-[10px] font-black uppercase tracking-widest">Core CPU</p>
                  <p className="text-slate-900 dark:text-white font-mono font-bold text-lg">ESP32 BioSync</p>
                </div>
                <div className="space-y-1">
                  <p className="text-slate-400 dark:text-white/30 text-[10px] font-black uppercase tracking-widest">A/D Converter</p>
                  <p className="text-slate-900 dark:text-white font-mono font-bold text-lg">Built-in 12-bit</p>
                </div>
                <div className="space-y-1">
                  <p className="text-slate-400 dark:text-white/30 text-[10px] font-black uppercase tracking-widest">Status Node</p>
                  <div className="flex items-center gap-2">
                    <div className={`w-2 h-2 rounded-full ${activeDevice && !isOffline ? 'bg-emerald-500 animate-ping' : 'bg-red-500'}`} />
                    <p className={`${activeDevice && !isOffline ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-500'} font-mono font-bold text-lg uppercase`}>
                      {activeDevice && !isOffline ? 'Nominal' : 'Offline'}
                    </p>
                  </div>
                </div>
                <div className="space-y-1">
                  <p className="text-slate-400 dark:text-white/30 text-[10px] font-black uppercase tracking-widest">Latensi Sinkronisasi</p>
                  <p className="text-slate-900 dark:text-white font-mono font-bold text-lg">
                    {isOffline ? '—' : '12ms'} <span className="text-slate-400 dark:text-white/20 text-xs">(Rata-rata)</span>
                  </p>
                </div>
              </div>
            </div>

            <div className="glass rounded-[1.5rem] p-8 border border-slate-200 dark:border-white/5 relative overflow-hidden group mt-4">
              <div className="relative z-10">
                <div className="flex items-center gap-4 mb-6">
                  <div className="p-3 rounded-2xl bg-blue-500/10 text-blue-600 dark:text-blue-400 border border-blue-500/20">
                    <Cpu size={24} />
                  </div>
                  <h3 className="text-slate-900 dark:text-white font-black text-xl tracking-tight">Konektivitas Industrial</h3>
                </div>
                <p className="text-slate-600 dark:text-white/40 text-sm leading-relaxed mb-8 max-w-sm">
                  Sistem pemantauan ini dirancang untuk menjaga keamanan dan akurasi tinggi menggunakan transmisi data terenkripsi (AES-256) langsung dari sensor lapangan.
                </p>
                <div className="flex gap-4">
                  <div className="w-full h-1 bg-slate-200 dark:bg-white/5 rounded-full overflow-hidden">
                    <div className={`h-full bg-blue-500 transition-all duration-1000 ${isOffline ? 'w-0' : 'w-4/5 group-hover:w-full'}`} />
                  </div>
                </div>
              </div>
              <Cpu size={200} className="absolute -right-20 -bottom-20 text-slate-900/[0.03] dark:text-white/[0.02] -rotate-12 group-hover:rotate-0 transition-transform duration-1000" />
            </div>
          </div>
        )}
      </main>

      <footer id="protocol" className="border-t border-slate-200 dark:border-white/5 py-12 mt-12 bg-slate-100/50 dark:bg-black/20">
        <div className="max-w-7xl mx-auto px-4 md:px-12 flex flex-col md:flex-row items-center justify-between gap-8">
          <div className="flex flex-col items-center md:items-start gap-4">
            <div className="flex items-center gap-3">
              {isOffline
                ? <WifiOff className="w-8 h-8 opacity-30 text-slate-800 dark:text-white" />
                : <Wifi className="w-8 h-8 opacity-50 text-slate-800 dark:text-white" />
              }
              <span className="text-slate-900 dark:text-white font-black tracking-tighter text-xl">OmniSync</span>
            </div>
            <p className="text-slate-400 dark:text-white/30 text-[10px] font-bold uppercase tracking-[0.2em]">
              Pusat Kualitas Lingkungan Terpadu
            </p>
          </div>
          <div className="flex items-center gap-8">
            <button onClick={() => alert('Dokumen Protokol SOP Pemantauan sedang diunduh...')} className="text-slate-500 hover:text-slate-900 dark:text-white/40 dark:hover:text-white transition-colors text-[10px] font-bold uppercase tracking-widest cursor-pointer">
              Panduan
            </button>
            <a href="#" className="text-slate-500 hover:text-slate-900 dark:text-white/40 dark:hover:text-white transition-colors text-[10px] font-bold uppercase tracking-widest cursor-pointer">
              Lokasi
            </a>
            <button onClick={() => alert('Anda dapat menghubungi tim dukungan di: support@biosync.id')} className="text-slate-500 hover:text-slate-900 dark:text-white/40 dark:hover:text-white transition-colors text-[10px] font-bold uppercase tracking-widest cursor-pointer">
              Bantuan
            </button>
          </div>
          <p className="text-slate-400 dark:text-white/20 text-[10px] font-bold uppercase tracking-widest flex items-center gap-2">
            Demokratisasi <Heart size={12} className="text-emerald-500" /> Data Lingkungan
          </p>
        </div>
      </footer>

      {/* Login Modal */}
      {showLoginModal && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-slate-900/50 backdrop-blur-sm animate-reveal">
          <div className="bg-white dark:bg-slate-900 rounded-3xl p-8 max-w-md w-full shadow-2xl border border-slate-200 dark:border-white/10 relative">
            <button onClick={() => { setShowLoginModal(false); setLoginError(''); }} className="absolute top-4 right-4 text-slate-400 hover:text-slate-600 dark:hover:text-white">
              <X size={20} />
            </button>
            <div className="mb-6 flex flex-col items-center">
              <div className="w-12 h-12 bg-slate-100 dark:bg-white/5 rounded-full flex items-center justify-center text-slate-800 dark:text-white mb-4">
                <LogIn size={24} />
              </div>
              <h2 className="text-2xl font-bold text-slate-900 dark:text-white tracking-tight">Login Administrator</h2>
              <p className="text-sm text-slate-500 dark:text-white/40 text-center mt-2">Masuk untuk melihat alat diagnostik hardware dan mengelola alat.</p>
            </div>
            <form onSubmit={handleLogin} className="space-y-4">
              <div>
                <label className="block text-xs font-bold text-slate-700 dark:text-white/70 uppercase tracking-wider mb-2">Email Admin</label>
                <input
                  type="email"
                  value={loginEmail}
                  onChange={(e) => setLoginEmail(e.target.value)}
                  placeholder="admin@biosync.com"
                  autoComplete="email"
                  className="w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-xl px-4 py-3 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all mb-4"
                  required
                />
                <label className="block text-xs font-bold text-slate-700 dark:text-white/70 uppercase tracking-wider mb-2">Password Akses</label>
                <input
                  type="password"
                  value={loginPassword}
                  onChange={(e) => setLoginPassword(e.target.value)}
                  placeholder="Masukkan password"
                  autoComplete="current-password"
                  className="w-full bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 rounded-xl px-4 py-3 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
                  required
                />
              </div>
              {loginError && (
                <p className="text-xs font-bold text-red-500 bg-red-50 dark:bg-red-500/10 p-2 rounded-lg">{loginError}</p>
              )}
              <button
                type="submit"
                disabled={isLoggingIn}
                className="w-full bg-slate-900 text-white dark:bg-white dark:text-slate-900 font-bold rounded-xl px-4 py-3 hover:bg-slate-800 dark:hover:bg-slate-200 transition-colors mt-2 disabled:opacity-50"
              >
                {isLoggingIn ? 'Memproses...' : 'Konfirmasi Login'}
              </button>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
