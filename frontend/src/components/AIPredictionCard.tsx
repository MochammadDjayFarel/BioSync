import { Brain, Sparkles, TrendingUp } from 'lucide-react';
import { Prediction } from '../data/api';

interface AIPredictionCardProps {
  prediction: Prediction | null;
  mode: 'air' | 'water';
}

export default function AIPredictionCard({ prediction, mode }: AIPredictionCardProps) {
  const isAir = mode === 'air';

  if (!prediction) {
    return (
      <div className="glass rounded-[2rem] p-8 border border-slate-200 dark:border-white/5 relative overflow-hidden flex flex-col justify-between min-h-[300px]">
        <div className="relative z-10 space-y-4">
          <div className="flex items-center gap-3 mb-6">
            <div className="p-3 rounded-2xl bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 border border-indigo-500/20">
              <Brain size={24} />
            </div>
            <h3 className="text-slate-900 dark:text-white font-black text-xl tracking-tight">AI Foresight</h3>
          </div>
          <p className="text-slate-500 dark:text-white/40 text-sm">
            Data prediksi AI belum tersedia atau sedang disinkronkan. Model machine learning mungkin sedang memproses batch terbaru.
          </p>
        </div>
      </div>
    );
  }

  // confidence_score bisa null — tampilkan "N/A" jika tidak ada
  const confidencePct =
    prediction.confidence_score != null
      ? `${(prediction.confidence_score * 100).toFixed(0)}%`
      : 'N/A';

  const isHighConfidence =
    prediction.confidence_score != null && prediction.confidence_score > 0.8;

  return (
    <div className="glass rounded-[2rem] p-6 lg:p-8 border border-slate-200 dark:border-white/5 relative overflow-hidden group hover:border-indigo-400/50 transition-all duration-500 shrink-0">
      {/* Background gradient */}
      <div className="absolute inset-0 bg-gradient-to-br from-indigo-500/5 to-purple-500/5 opacity-50 group-hover:opacity-100 transition-opacity duration-1000 pointer-events-none" />

      <div className="relative z-10 flex flex-col h-full">
        {/* Header */}
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 mb-6">
          <div className="flex items-center gap-3">
            <div className="p-3 rounded-2xl bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 border border-indigo-500/20 group-hover:scale-110 transition-transform duration-500">
              <Brain size={24} className="animate-pulse" />
            </div>
            <div>
              <h3 className="text-slate-900 dark:text-white font-black text-xl tracking-tight flex items-center gap-2">
                BioSync AI
                <Sparkles size={16} className="text-amber-500" />
              </h3>
              <p className="text-[10px] font-bold text-slate-400 dark:text-white/30 uppercase tracking-[0.2em] mt-0.5">
                Model: {prediction.ml_model_used || '-'}
              </p>
            </div>
          </div>

          <div
            className={`self-start md:self-auto px-3 py-1 rounded-full text-xs font-bold flex items-center gap-1.5 ${
              isHighConfidence
                ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20'
                : 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20'
            }`}
          >
            <TrendingUp size={12} />
            {confidencePct} Confidence
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Narasi LLM */}
          <div className="bg-slate-100/50 dark:bg-black/20 rounded-2xl p-6 border border-slate-200/50 dark:border-white/5 lg:col-span-2 flex items-center">
            <p className="text-slate-700 dark:text-white/80 text-sm leading-relaxed font-medium">
              {prediction.summary || 'Menunggu analisis narasi dari model AI...'}
            </p>
          </div>

          {/* Nilai prediksi */}
          <div className="grid grid-cols-2 gap-4 bg-slate-100/30 dark:bg-white/5 p-6 rounded-2xl border border-slate-200/50 dark:border-white/5 place-content-center">
            <div className="flex flex-col col-span-2 mb-2">
              <span className="text-[10px] font-bold text-slate-400 dark:text-white/30 uppercase tracking-widest mb-1">
                Tanggal Target
              </span>
              <span className="text-lg font-mono font-bold text-slate-900 dark:text-white">
                {new Date(prediction.prediction_date).toLocaleDateString('id-ID', {
                  day: 'numeric',
                  month: 'long',
                  year: 'numeric',
                })}
              </span>
            </div>

            {isAir ? (
              <>
                <div className="flex flex-col">
                  <span className="text-[10px] font-bold text-slate-400 dark:text-white/30 uppercase tracking-widest mb-1">
                    Pred. AQI
                  </span>
                  <span className="text-sm font-mono font-bold text-slate-900 dark:text-white">
                    {prediction.predicted_mq135?.toFixed(1) ?? 'N/A'}
                  </span>
                </div>
                <div className="flex flex-col">
                  <span className="text-[10px] font-bold text-slate-400 dark:text-white/30 uppercase tracking-widest mb-1">
                    Pred. CO
                  </span>
                  <span className="text-sm font-mono font-bold text-slate-900 dark:text-white">
                    {prediction.predicted_mq7?.toFixed(1) ?? 'N/A'}
                  </span>
                </div>
              </>
            ) : (
              <div className="flex flex-col col-span-2">
                <span className="text-[10px] font-bold text-slate-400 dark:text-white/30 uppercase tracking-widest mb-1">
                  Pred. pH
                </span>
                <span className="text-sm font-mono font-bold text-slate-900 dark:text-white">
                  {prediction.predicted_ph != null ? `${prediction.predicted_ph.toFixed(1)} pH` : 'N/A'}
                </span>
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Decorative glow */}
      <div className="absolute -right-12 -bottom-12 w-48 h-48 bg-indigo-500/10 blur-[50px] rounded-full pointer-events-none" />
    </div>
  );
}
