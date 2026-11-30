import { WasteResource } from "@/lib/api";

const actionColors: Record<string, string> = {
  stop: "bg-amber-500/20 text-amber-300",
  delete: "bg-rose-500/20 text-rose-300",
  release: "bg-rose-500/20 text-rose-300",
  downsize: "bg-sky-500/20 text-sky-300",
};

const providerColors: Record<string, string> = {
  aws: "bg-orange-500/20 text-orange-300",
  azure: "bg-blue-500/20 text-blue-300",
  gcp: "bg-red-500/20 text-red-300",
};

export function WasteTable({ items }: { items: WasteResource[] }) {
  if (!items.length) {
    return <p className="text-slate-500">No waste resources detected.</p>;
  }

  return (
    <div className="overflow-x-auto rounded-xl border border-slate-800">
      <table className="w-full text-left text-sm">
        <thead className="bg-slate-900/80 text-slate-400">
          <tr>
            <th className="px-4 py-3 font-medium">Cloud</th>
            <th className="px-4 py-3 font-medium">Resource</th>
            <th className="px-4 py-3 font-medium">Type</th>
            <th className="px-4 py-3 font-medium">Monthly Cost</th>
            <th className="px-4 py-3 font-medium">Reason</th>
            <th className="px-4 py-3 font-medium">Action</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-800">
          {items.map((w) => (
            <tr key={w.id} className="hover:bg-slate-900/50">
              <td className="px-4 py-3">
                <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium uppercase ${providerColors[w.provider] || "bg-slate-700 text-slate-300"}`}>
                  {w.provider}
                </span>
              </td>
              <td className="px-4 py-3">
                <div className="font-medium text-slate-200">{w.name || w.resource_id}</div>
                <div className="text-xs text-slate-500">{w.resource_id}</div>
              </td>
              <td className="px-4 py-3 uppercase text-slate-400">{w.type}</td>
              <td className="px-4 py-3 font-semibold text-rose-300">
                ${w.monthly_cost.toFixed(2)}
              </td>
              <td className="px-4 py-3 text-slate-400 max-w-xs">{w.reason}</td>
              <td className="px-4 py-3">
                <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium ${actionColors[w.action] || "bg-slate-700 text-slate-300"}`}>
                  {w.action}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
