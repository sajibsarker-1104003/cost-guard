import { api } from "@/lib/api";
import { DashboardClient } from "@/components/DashboardClient";
import Link from "next/link";

export const dynamic = "force-dynamic";

export default async function DashboardPage() {
  let data: any = null;
  let error: string | null = null;

  try {
    data = await api.getDashboard();
  } catch (e: any) {
    error = e.message || "Failed to load dashboard";
  }

  if (error || !data) {
    return (
      <main className="min-h-screen p-8">
        <div className="mx-auto max-w-5xl">
          <div className="flex items-center justify-between">
            <h1 className="text-2xl font-bold text-white">Cost Guard</h1>
            <Link href="/settings" className="text-sm text-slate-400 hover:text-white">
              ⚙️ Settings
            </Link>
          </div>
          <div className="mt-8 rounded-xl border border-rose-500/40 bg-rose-500/10 p-6">
            <p className="font-medium text-rose-300">Backend not reachable</p>
            <p className="mt-2 text-sm text-slate-400">
              Make sure the Go server is running on port 8080:
            </p>
            <pre className="mt-3 rounded bg-slate-900 p-3 text-sm text-slate-300">
              cd backend && go run ./cmd/server
            </pre>
            <p className="mt-3 text-xs text-slate-500">{error}</p>
          </div>
        </div>
      </main>
    );
  }

  const summaries = data.summaries ?? [];
  const total_spend = data.total_spend ?? 0;
  const total_projected = data.total_projected ?? 0;
  const top_waste = data.top_waste ?? [];
  const recent_anomalies = data.recent_anomalies ?? [];
  const top_services = data.top_services ?? [];
  const primary = summaries[0] ?? null;

  return (
    <main className="min-h-screen">
      <header className="border-b border-slate-800 bg-slate-950/80 backdrop-blur sticky top-0 z-10">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-sky-500/20 text-sky-400 font-bold">
              CG
            </div>
            <div>
              <h1 className="text-lg font-semibold text-white">Cost Guard</h1>
              <p className="text-xs text-slate-500">Multi-cloud cost optimization</p>
            </div>
          </div>
          <div className="flex items-center gap-4">
            <span className="text-xs text-slate-500 hidden sm:inline">
              {primary?.last_updated
                ? `Updated ${new Date(primary.last_updated).toLocaleString()}`
                : ""}
            </span>
            <Link
              href="/settings"
              className="text-sm rounded-lg border border-slate-700 px-3 py-1.5 text-slate-300 hover:bg-slate-800 hover:text-white transition"
            >
              ⚙️ Settings
            </Link>
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-6xl px-6 py-8">
        <DashboardClient
          summaries={summaries}
          total_spend={total_spend}
          total_projected={total_projected}
          top_waste={top_waste}
          recent_anomalies={recent_anomalies}
          top_services={top_services}
        />
      </div>
    </main>
  );
}
