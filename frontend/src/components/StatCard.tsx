interface StatCardProps {
  title: string;
  value: string;
  subtitle?: string;
  trend?: number;
  accent?: "green" | "red" | "blue" | "amber";
}

export function StatCard({ title, value, subtitle, trend, accent = "blue" }: StatCardProps) {
  const accentMap = {
    green: "from-emerald-500/20 to-emerald-500/5 border-emerald-500/30",
    red: "from-rose-500/20 to-rose-500/5 border-rose-500/30",
    blue: "from-sky-500/20 to-sky-500/5 border-sky-500/30",
    amber: "from-amber-500/20 to-amber-500/5 border-amber-500/30",
  };

  return (
    <div className={`rounded-xl border bg-gradient-to-br p-5 ${accentMap[accent]}`}>
      <p className="text-sm font-medium text-slate-400">{title}</p>
      <p className="mt-1 text-2xl font-bold tracking-tight text-white">{value}</p>
      {(subtitle || trend !== undefined) && (
        <div className="mt-2 flex items-center gap-2 text-sm">
          {trend !== undefined && (
            <span className={trend >= 0 ? "text-rose-400" : "text-emerald-400"}>
              {trend >= 0 ? "↑" : "↓"} {Math.abs(trend).toFixed(1)}%
            </span>
          )}
          {subtitle && <span className="text-slate-500">{subtitle}</span>}
        </div>
      )}
    </div>
  );
}
