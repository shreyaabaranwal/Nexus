"use client";

import { useEffect, useState } from "react";
import { getInvoice, chargeInvoice, Invoice } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

export default function BillingPage() {
  const { organizationID } = useAuth();
  const [invoice, setInvoice] = useState<Invoice | null>(null);
  const [chargeResult, setChargeResult] = useState<{ stripe_invoice_id: string; cost_cents: number } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [charging, setCharging] = useState(false);

  useEffect(() => {
    if (!organizationID) return;
    getInvoice(organizationID).then(setInvoice).catch((e) => setError(e.message));
  }, [organizationID]);

  async function handleCharge() {
    if (!organizationID) return;
    setError(null);
    setCharging(true);
    try {
      const res = await chargeInvoice(organizationID);
      setChargeResult(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create Stripe invoice");
    } finally {
      setCharging(false);
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-medium mb-1">Billing</h1>
      <p className="text-text-secondary text-sm mb-8">
        Rolling 30-day usage window — computed live, not a stored invoice history.
      </p>

      {error && <p className="text-sm text-status-red mb-4">{error}</p>}

      {invoice && (
        <>
          <div className="grid grid-cols-3 gap-4 mb-8">
            <Stat label="Jobs" value={invoice.job_count} />
            <Stat label="CPU-seconds" value={invoice.total_cpu_seconds.toFixed(2)} />
            <Stat label="Plan tier" value={invoice.plan_tier} />
          </div>

          <div className="p-6 rounded-md bg-bg-surface border border-border mb-6">
            <p className="text-sm text-text-secondary mb-1">Current period cost</p>
            <p className="text-3xl font-mono font-medium mb-4">
              ${(invoice.cost_cents / 100).toFixed(2)}
            </p>
            <button
              onClick={handleCharge}
              disabled={charging || invoice.cost_cents <= 0}
              className="px-4 py-2 rounded-sm bg-accent-blue text-bg text-sm font-medium hover:bg-accent-blue/90 transition-colors disabled:opacity-50"
            >
              {charging ? "Creating invoice…" : "Generate Stripe invoice"}
            </button>
            {invoice.cost_cents <= 0 && (
              <p className="text-xs text-text-muted mt-2">No billable usage in this period yet.</p>
            )}
          </div>

          {chargeResult && (
            <div className="p-4 rounded-md bg-status-green/5 border border-status-green/20">
              <p className="text-sm text-status-green font-medium mb-1">Invoice created</p>
              <p className="text-xs font-mono text-text-secondary">{chargeResult.stripe_invoice_id}</p>
            </div>
          )}
        </>
      )}
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="p-4 rounded-md bg-bg-surface border border-border">
      <p className="text-xs text-text-secondary mb-1">{label}</p>
      <p className="text-lg font-mono font-medium">{value}</p>
    </div>
  );
}