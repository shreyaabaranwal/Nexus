"use client";

import { useEffect, useState } from "react";
import { getInvoice, Invoice } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

export default function DashboardOverview() {
  const { organizationID } = useAuth();
  const [invoice, setInvoice] = useState<Invoice | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!organizationID) return;
    getInvoice(organizationID)
      .then(setInvoice)
      .catch((e) => setError(e.message));
  }, [organizationID]);

  return (
    <div>
      <h1 className="text-2xl font-medium mb-1">Overview</h1>
      <p className="text-text-secondary text-sm mb-8">Last 30 days, computed live from usage records.</p>

      {error && <p className="text-status-red text-sm">{error}</p>}

      <div className="grid grid-cols-3 gap-4">
        <StatCard label="Jobs run" value={invoice?.job_count ?? "—"} />
        <StatCard label="CPU-seconds used" value={invoice?.total_cpu_seconds?.toFixed(2) ?? "—"} />
        <StatCard label="Current cost" value={invoice ? `$${(invoice.cost_cents / 100).toFixed(2)}` : "—"} />
      </div>
    </div>
  );
}

function StatCard({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="p-5 rounded-md bg-bg-surface border border-border">
      <p className="text-xs text-text-secondary mb-2">{label}</p>
      <p className="text-2xl font-medium font-mono">{value}</p>
    </div>
  );
}