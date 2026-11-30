"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { CloudFilter, FilterCloudId } from "./CloudFilter";
import { StatCard } from "./StatCard";
import { WasteTable } from "./WasteTable";
import { AnomalyList } from "./AnomalyList";
import { ServiceBreakdown } from "./ServiceBreakdown";
import {
  loadCloudSettings,
  getEnabledCloudIds,
  type CloudConnection,
} from "@/lib/cloud-settings";
import type {
  CostSummary,
  CostBreakdownItem,
  Anomaly,
  WasteResource,
} from "@/lib/api";

interface Props {
  summaries: CostSummary[];
  total_spend: number;
  total_projected: number;
  top_waste: WasteResource[];
  recent_anomalies: Anomaly[];
  top_services: CostBreakdownItem[];
}

export function DashboardClient({
  summaries,
  total_spend,
  total_projected,
  top_waste,
  recent_anomalies,
  top_services,
}: Props) {
  const [cloud, setCloud] = useState<FilterCloudId>("all");
  const [settings, setSettings] = useState<CloudConnection[]>([]);

  useEffect(() => {
    setSettings(loadCloudSettings());
  }, []);

  const enabledIds = useMemo(() => getEnabledCloudIds(settings), [settings]);

  // Only show clouds that are both returned by API and enabled in settings
  const available = useMemo(() => {
    const fromApi = summaries.map((s) => s.provider).filter(Boolean);
    if (enabledIds.length === 0) return fromApi;
    return fromApi.filter((p) => enabledIds.includes(p as any));
  }, [summaries, enabledIds]);

  // If current selection is no longer available, reset to all
  useEffect(() => {
    if (cloud !== "all" && !available.includes(cloud)) {
      setCloud("all");
    }
  }, [cloud, available]);

  const filteredSummaries = useMemo(() => {
    let list = summaries;
    if (enabledIds.length > 0) {
      list = list.filter((s) => enabledIds.includes(s.provider as any));
    }
    if (cloud !== "all") {
      list = list.filter((s) => s.provider === cloud);
    }
    return list;
  }, [summaries, cloud, enabledIds]);

  const filteredWaste = useMemo(() => {
    let list = top_waste;
    if (enabledIds.length > 0) {
      list = list.filter((w) => enabledIds.includes(w.provider as any));
    }
    if (cloud !== "all") {
      list = list.filter((w) => w.provider === cloud);
    }
    return list;
  }, [top_waste, cloud, enabledIds]);

  const filteredAnomalies = useMemo(() => {
    let list = recent_anomalies;
    if (enabledIds.length > 0) {
      list = list.filter((a) => enabledIds.includes(a.provider as any));
    }
    if (cloud !== "all") {
      list = list.filter((a) => a.provider === cloud);
    }
    return list;
  }, [recent_anomalies, cloud, enabledIds]);

  const spend =
    cloud === "all"
      ? filteredSummaries.reduce((s, x) => s + (x.current_month_spend || 0), 0)
      : filteredSummaries.reduce((s, x) => s + (x.current_month_spend || 0), 0);

  const projected =
    cloud === "all"
      ? filteredSummaries.reduce((s, x) => s + (x.projected_month_end || 0), 0)
      : filteredSummaries.reduce((s, x) => s + (x.projected_month_end || 0), 0);

  const totalWaste = filteredWaste.reduce(
    (s, w) => s + (w.monthly_cost || 0),
    0
  );

  const primary = filteredSummaries[0] ?? null;

  return (
    <>
      <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <CloudFilter value={cloud} onChange={setCloud} available={available} />
        <div className="flex items-center gap-3">
          <p className="text-xs text-slate-500">
            Showing{" "}
            <span className="text-slate-300 font-medium">
              {cloud === "all" ? "all clouds" : cloud.toUpperCase()}
            </span>
          </p>
          <Link
            href="/settings"
            className="text-xs rounded-lg border border-slate-700 px-3 py-1.5 text-slate-300 hover:bg-slate-800 hover:text-white transition"
          >
            ⚙️ Settings
          </Link>
        </div>
      </div>

      <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        <StatCard
          title="Current Spend"
          value={`$${Number(spend).toLocaleString(undefined, {
            maximumFractionDigits: 0,
          })}`}
          trend={primary?.month_over_month_change_pct}
          subtitle={cloud === "all" ? "filtered clouds" : cloud.toUpperCase()}
          accent="blue"
        />
        <StatCard
          title="Projected Month-End"
          value={`$${Number(projected).toLocaleString(undefined, {
            maximumFractionDigits: 0,
          })}`}
          accent="amber"
        />
        <StatCard
          title="Detected Waste"
          value={`$${totalWaste.toFixed(0)}`}
          subtitle={`${filteredWaste.length} resources`}
          accent="red"
        />
        <StatCard
          title="Anomalies"
          value={String(filteredAnomalies.length)}
          subtitle="recent"
          accent={filteredAnomalies.length > 0 ? "red" : "green"}
        />
      </section>

      {cloud === "all" && filteredSummaries.length > 0 && (
        <section className="grid gap-4 sm:grid-cols-3 mb-8">
          {filteredSummaries.map((s) => (
            <button
              key={s.provider}
              type="button"
              onClick={() => setCloud(s.provider as FilterCloudId)}
              className="rounded-xl border border-slate-800 bg-slate-900/40 p-4 text-left
                         hover:border-sky-500/50 transition-colors cursor-pointer"
            >
              <p className="text-xs uppercase text-slate-500">{s.provider}</p>
              <p className="text-xl font-bold text-white mt-1">
                $
                {Number(s.current_month_spend || 0).toLocaleString(undefined, {
                  maximumFractionDigits: 0,
                })}
              </p>
              <p className="text-xs text-slate-400 mt-1">
                Projected $
                {Number(s.projected_month_end || 0).toLocaleString(undefined, {
                  maximumFractionDigits: 0,
                })}
              </p>
              <p className="text-xs text-sky-400 mt-2">Click to focus →</p>
            </button>
          ))}
        </section>
      )}

      <div className="grid gap-8 lg:grid-cols-5 mb-8">
        <section className="lg:col-span-2 rounded-xl border border-slate-800 bg-slate-900/40 p-5">
          <h2 className="mb-4 text-sm font-semibold uppercase tracking-wider text-slate-400">
            Top Services
          </h2>
          <ServiceBreakdown items={top_services} />
        </section>

        <section className="lg:col-span-3 rounded-xl border border-slate-800 bg-slate-900/40 p-5">
          <h2 className="mb-4 text-sm font-semibold uppercase tracking-wider text-slate-400">
            Recent Anomalies
          </h2>
          <AnomalyList items={filteredAnomalies} />
        </section>
      </div>

      <section className="rounded-xl border border-slate-800 bg-slate-900/40 p-5">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-slate-400">
            Waste & Idle Resources
          </h2>
          <span className="text-xs text-slate-500">
            Potential savings:{" "}
            <span className="font-semibold text-emerald-400">
              ${totalWaste.toFixed(2)}
            </span>
          </span>
        </div>
        <WasteTable items={filteredWaste} />
      </section>
    </>
  );
}
