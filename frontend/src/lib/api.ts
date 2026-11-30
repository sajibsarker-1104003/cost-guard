const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

export interface CostSummary {
  provider: string;
  current_month_spend: number;
  projected_month_end: number;
  previous_month_spend: number;
  month_over_month_change_pct: number;
  currency: string;
  last_updated: string;
}

export interface CostBreakdownItem {
  service: string;
  amount: number;
  percentage: number;
  change_pct?: number;
}

export interface Anomaly {
  id: string;
  provider: string;
  service: string;
  resource_id?: string;
  type: string;
  severity: string;
  description: string;
  amount: number;
  detected_at: string;
  suggestion: string;
}

export interface WasteResource {
  id: string;
  provider: string;
  type: string;
  resource_id: string;
  name?: string;
  region: string;
  monthly_cost: number;
  reason: string;
  suggestion: string;
  action: string;
  confidence: number;
}

export interface Recommendation {
  id: string;
  provider: string;
  title: string;
  description: string;
  estimated_monthly_savings: number;
  effort: string;
  category: string;
  terraform_snippet?: string;
  cli_command?: string;
}

export interface DashboardData {
  summaries: CostSummary[];
  total_spend: number;
  total_projected: number;
  top_waste: WasteResource[];
  recent_anomalies: Anomaly[];
  top_services: CostBreakdownItem[];
}

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, { next: { revalidate: 60 } });
  if (!res.ok) throw new Error(`API error ${res.status}: ${await res.text()}`);
  return res.json();
}

export const api = {
  getDashboard: () => fetchJSON<DashboardData>("/dashboard"),
  getSummary: () => fetchJSON<CostSummary[]>("/costs/summary"),
  getBreakdown: () => fetchJSON<any[]>("/costs/breakdown"),
  getAnomalies: () => fetchJSON<Anomaly[]>("/anomalies"),
  getWaste: () => fetchJSON<WasteResource[]>("/waste"),
  getRecommendations: () => fetchJSON<Recommendation[]>("/recommendations"),
};
