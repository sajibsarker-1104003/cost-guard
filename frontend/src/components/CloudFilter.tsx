"use client";

export type FilterCloudId = "all" | "aws" | "azure" | "gcp";

const CLOUDS: { id: FilterCloudId; label: string; color: string }[] = [
  { id: "all", label: "All Clouds", color: "bg-slate-500" },
  { id: "aws", label: "AWS", color: "bg-orange-500" },
  { id: "azure", label: "Azure", color: "bg-blue-500" },
  { id: "gcp", label: "GCP", color: "bg-red-500" },
];

interface Props {
  value: FilterCloudId;
  onChange: (v: FilterCloudId) => void;
  available: string[];
}

export function CloudFilter({ value, onChange, available }: Props) {
  return (
    <div className="flex flex-wrap gap-2">
      {CLOUDS.map((c) => {
        const isAvailable = c.id === "all" || available.includes(c.id);
        const active = value === c.id;

        return (
          <button
            key={c.id}
            type="button"
            disabled={!isAvailable}
            onClick={() => {
              if (isAvailable) onChange(c.id);
            }}
            className={[
              "inline-flex items-center gap-2 rounded-full px-4 py-1.5 text-sm font-medium border transition-all",
              active
                ? "bg-white text-slate-900 border-white shadow"
                : "bg-slate-900/80 text-slate-300 border-slate-700 hover:border-slate-500 hover:bg-slate-800",
              !isAvailable ? "opacity-30 cursor-not-allowed" : "cursor-pointer",
            ].join(" ")}
          >
            {c.id !== "all" && (
              <span className={`h-2.5 w-2.5 rounded-full ${c.color}`} />
            )}
            {c.label}
          </button>
        );
      })}
    </div>
  );
}
