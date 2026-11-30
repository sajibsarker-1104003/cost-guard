export type CloudId = "aws" | "azure" | "gcp";

export interface CloudConnection {
  id: CloudId;
  name: string;
  enabled: boolean;
  connected: boolean;
  // display-only / future use
  region?: string;
  accountLabel?: string;
}

const STORAGE_KEY = "cost-guard-cloud-settings";

const DEFAULTS: CloudConnection[] = [
  { id: "aws", name: "Amazon Web Services", enabled: true, connected: true, region: "us-east-1", accountLabel: "Mock account" },
  { id: "azure", name: "Microsoft Azure", enabled: true, connected: true, region: "eastus", accountLabel: "Mock subscription" },
  { id: "gcp", name: "Google Cloud", enabled: true, connected: true, region: "us-central1", accountLabel: "Mock project" },
];

export function loadCloudSettings(): CloudConnection[] {
  if (typeof window === "undefined") return DEFAULTS;
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return DEFAULTS;
    const parsed = JSON.parse(raw) as CloudConnection[];
    // merge with defaults so new fields survive upgrades
    return DEFAULTS.map((d) => {
      const found = parsed.find((p) => p.id === d.id);
      return found ? { ...d, ...found } : d;
    });
  } catch {
    return DEFAULTS;
  }
}

export function saveCloudSettings(settings: CloudConnection[]) {
  if (typeof window === "undefined") return;
  localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
}

export function getEnabledCloudIds(settings: CloudConnection[]): CloudId[] {
  return settings.filter((c) => c.enabled && c.connected).map((c) => c.id);
}
