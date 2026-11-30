"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  loadCloudSettings,
  saveCloudSettings,
  type CloudConnection,
  type CloudId,
} from "@/lib/cloud-settings";

const PROVIDER_META: Record<
  CloudId,
  { color: string; description: string; fields: { key: string; label: string; placeholder: string }[] }
> = {
  aws: {
    color: "border-orange-500/40",
    description: "Cost Explorer + EC2 / EBS / RDS waste detection",
    fields: [
      { key: "accessKey", label: "Access Key ID", placeholder: "AKIA..." },
      { key: "secretKey", label: "Secret Access Key", placeholder: "••••••••" },
      { key: "region", label: "Default Region", placeholder: "us-east-1" },
    ],
  },
  azure: {
    color: "border-blue-500/40",
    description: "Cost Management + VM / Disk / IP waste detection",
    fields: [
      { key: "tenantId", label: "Tenant ID", placeholder: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" },
      { key: "clientId", label: "Client ID", placeholder: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" },
      { key: "clientSecret", label: "Client Secret", placeholder: "••••••••" },
      { key: "subscriptionId", label: "Subscription ID", placeholder: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" },
    ],
  },
  gcp: {
    color: "border-red-500/40",
    description: "Cloud Billing + GCE / Disk / SQL waste detection",
    fields: [
      { key: "projectId", label: "Project ID", placeholder: "my-gcp-project" },
      { key: "serviceAccount", label: "Service Account JSON path / key", placeholder: "path or paste key" },
    ],
  },
};

export default function SettingsPage() {
  const [settings, setSettings] = useState<CloudConnection[]>([]);
  const [draft, setDraft] = useState<Record<string, Record<string, string>>>({});
  const [saved, setSaved] = useState(false);
  const [expanded, setExpanded] = useState<CloudId | null>(null);

  useEffect(() => {
    const s = loadCloudSettings();
    setSettings(s);
    const d: Record<string, Record<string, string>> = {};
    s.forEach((c) => {
      d[c.id] = { region: c.region || "", accountLabel: c.accountLabel || "" };
    });
    setDraft(d);
  }, []);

  function updateCloud(id: CloudId, patch: Partial<CloudConnection>) {
    setSettings((prev) =>
      prev.map((c) => (c.id === id ? { ...c, ...patch } : c))
    );
    setSaved(false);
  }

  function handleSave() {
    const next = settings.map((c) => ({
      ...c,
      region: draft[c.id]?.region || c.region,
      accountLabel: draft[c.id]?.accountLabel || c.accountLabel,
      // MVP: marking connected when enabled (real OAuth/API later)
      connected: c.enabled,
    }));
    saveCloudSettings(next);
    setSettings(next);
    setSaved(true);
    setTimeout(() => setSaved(false), 2000);
  }

  function setField(cloudId: CloudId, key: string, value: string) {
    setDraft((prev) => ({
      ...prev,
      [cloudId]: { ...(prev[cloudId] || {}), [key]: value },
    }));
    setSaved(false);
  }

  return (
    <main className="min-h-screen">
      <header className="border-b border-slate-800 bg-slate-950/80 backdrop-blur sticky top-0 z-10">
        <div className="mx-auto flex max-w-3xl items-center justify-between px-6 py-4">
          <div className="flex items-center gap-3">
            <Link
              href="/"
              className="flex h-9 w-9 items-center justify-center rounded-lg bg-sky-500/20 text-sky-400 font-bold hover:bg-sky-500/30"
            >
              CG
            </Link>
            <div>
              <h1 className="text-lg font-semibold text-white">Settings</h1>
              <p className="text-xs text-slate-500">Connect & manage cloud accounts</p>
            </div>
          </div>
          <Link
            href="/"
            className="text-sm text-slate-400 hover:text-white transition"
          >
            ← Dashboard
          </Link>
        </div>
      </header>

      <div className="mx-auto max-w-3xl px-6 py-8 space-y-6">
        <div className="rounded-xl border border-slate-800 bg-slate-900/40 p-5">
          <h2 className="text-sm font-semibold text-slate-200 mb-1">
            Connected clouds
          </h2>
          <p className="text-xs text-slate-500 mb-5">
            Enable the clouds you want to monitor. Credentials are stored locally in this browser for now (MVP). Backend real connect comes next.
          </p>

          <div className="space-y-4">
            {settings.map((cloud) => {
              const meta = PROVIDER_META[cloud.id];
              const isOpen = expanded === cloud.id;

              return (
                <div
                  key={cloud.id}
                  className={`rounded-xl border bg-slate-950/50 p-4 ${meta.color}`}
                >
                  <div className="flex items-start justify-between gap-4">
                    <div>
                      <div className="flex items-center gap-2">
                        <h3 className="font-semibold text-white">{cloud.name}</h3>
                        <span
                          className={`text-[10px] uppercase tracking-wide rounded-full px-2 py-0.5 ${
                            cloud.enabled && cloud.connected
                              ? "bg-emerald-500/20 text-emerald-300"
                              : "bg-slate-700 text-slate-400"
                          }`}
                        >
                          {cloud.enabled && cloud.connected ? "Active" : "Off"}
                        </span>
                      </div>
                      <p className="text-xs text-slate-500 mt-1">{meta.description}</p>
                    </div>

                    {/* Toggle */}
                    <button
                      type="button"
                      onClick={() =>
                        updateCloud(cloud.id, {
                          enabled: !cloud.enabled,
                          connected: !cloud.enabled,
                        })
                      }
                      className={`relative h-7 w-12 shrink-0 rounded-full transition ${
                        cloud.enabled ? "bg-sky-500" : "bg-slate-700"
                      }`}
                    >
                      <span
                        className={`absolute top-0.5 h-6 w-6 rounded-full bg-white transition ${
                          cloud.enabled ? "left-5" : "left-0.5"
                        }`}
                      />
                    </button>
                  </div>

                  <button
                    type="button"
                    onClick={() => setExpanded(isOpen ? null : cloud.id)}
                    className="mt-3 text-xs text-sky-400 hover:text-sky-300"
                  >
                    {isOpen ? "Hide connection details ▲" : "Configure connection ▼"}
                  </button>

                  {isOpen && (
                    <div className="mt-4 space-y-3 border-t border-slate-800 pt-4">
                      {meta.fields.map((f) => (
                        <div key={f.key}>
                          <label className="block text-xs text-slate-400 mb-1">
                            {f.label}
                          </label>
                          <input
                            type={
                              f.key.toLowerCase().includes("secret") ||
                              f.key.toLowerCase().includes("key")
                                ? "password"
                                : "text"
                            }
                            placeholder={f.placeholder}
                            value={draft[cloud.id]?.[f.key] || ""}
                            onChange={(e) =>
                              setField(cloud.id, f.key, e.target.value)
                            }
                            className="w-full rounded-lg border border-slate-700 bg-slate-900 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-600 focus:border-sky-500 focus:outline-none"
                          />
                        </div>
                      ))}
                      <p className="text-[11px] text-slate-600">
                        MVP: values stay in browser localStorage. Real API validation will be added later.
                      </p>
                    </div>
                  )}
                </div>
              );
            })}
          </div>

          <div className="mt-6 flex items-center gap-3">
            <button
              type="button"
              onClick={handleSave}
              className="rounded-lg bg-sky-500 px-4 py-2 text-sm font-medium text-white hover:bg-sky-400 transition"
            >
              Save settings
            </button>
            {saved && (
              <span className="text-sm text-emerald-400">Saved ✓</span>
            )}
            <Link
              href="/"
              className="ml-auto text-sm text-slate-400 hover:text-white"
            >
              Back to dashboard →
            </Link>
          </div>
        </div>

        <div className="rounded-xl border border-slate-800 bg-slate-900/30 p-4 text-xs text-slate-500">
          <p className="font-medium text-slate-400 mb-1">How it works</p>
          <ul className="list-disc list-inside space-y-1">
            <li>Toggle a cloud Off to hide it from the dashboard filter.</li>
            <li>Configure credentials per cloud (stored locally for now).</li>
            <li>Backend already returns AWS + Azure + GCP mock data together.</li>
          </ul>
        </div>
      </div>
    </main>
  );
}
