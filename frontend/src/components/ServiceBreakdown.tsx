import { CostBreakdownItem } from "@/lib/api";

export function ServiceBreakdown({ items }: { items: CostBreakdownItem[] }) {
  if (!items || !items.length) {
    return <p className="text-slate-500 text-sm">No service data</p>;
  }

  const max = Math.max(...items.map((i) => i.amount || 0), 1);

  return (
    <div className="space-y-3">
      {items.map((item, idx) => (
        <div key={item.service || idx}>
          <div className="flex justify-between text-sm mb-1">
            <span className="text-slate-300 truncate max-w-[70%]">
              {item.service || "Unknown"}
            </span>
            <span className="font-medium text-slate-200">
              ${(item.amount || 0).toFixed(2)}
            </span>
          </div>
          <div className="h-2 rounded-full bg-slate-800 overflow-hidden">
            <div
              className="h-full rounded-full bg-gradient-to-r from-sky-500 to-cyan-400"
              style={{ width: `${((item.amount || 0) / max) * 100}%` }}
            />
          </div>
          <p className="text-xs text-slate-500 mt-0.5">
            {(item.percentage || 0).toFixed(1)}%
          </p>
        </div>
      ))}
    </div>
  );
}
