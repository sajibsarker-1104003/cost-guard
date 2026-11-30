import { Anomaly } from "@/lib/api";

const severityColors: Record<string, string> = {
  high: "border-rose-500/50 bg-rose-500/10",
  medium: "border-amber-500/50 bg-amber-500/10",
  low: "border-slate-600 bg-slate-800/50",
};

export function AnomalyList({ items }: { items: Anomaly[] }) {
  if (!items.length) {
    return <p className="text-slate-500">No anomalies detected recently.</p>;
  }

  return (
    <div className="space-y-3">
      {items.map((a) => (
        <div
          key={a.id}
          className={`rounded-lg border p-4 ${severityColors[a.severity] || severityColors.low}`}
        >
          <div className="flex items-start justify-between gap-4">
            <div>
              <p className="font-medium text-slate-100">{a.service}</p>
              <p className="mt-1 text-sm text-slate-400">{a.description}</p>
              <p className="mt-2 text-xs text-slate-500">
                {new Date(a.detected_at).toLocaleString()} · {a.type}
              </p>
            </div>
            <div className="text-right">
              <p className="text-lg font-bold text-rose-300">${a.amount.toFixed(2)}</p>
              <span className="text-xs uppercase text-slate-500">{a.severity}</span>
            </div>
          </div>
          {a.suggestion && (
            <p className="mt-3 text-sm text-sky-300/90 border-t border-slate-700/50 pt-2">
              💡 {a.suggestion}
            </p>
          )}
        </div>
      ))}
    </div>
  );
}
