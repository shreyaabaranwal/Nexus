"use client";

import { useState } from "react";
import { createAPIKey, revokeAPIKey, CreateAPIKeyResponse } from "@/lib/api";

export default function APIKeysPage() {
  const [role, setRole] = useState<"admin" | "agent" | "viewer">("agent");
  const [created, setCreated] = useState<CreateAPIKeyResponse[]>([]);
  const [revokeId, setRevokeId] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleCreate() {
    setError(null);
    setLoading(true);
    try {
      const key = await createAPIKey(role);
      setCreated((prev) => [key, ...prev]);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create key");
    } finally {
      setLoading(false);
    }
  }

  async function handleRevoke(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await revokeAPIKey(revokeId);
      setRevokeId("");
      setCreated((prev) => prev.filter((k) => k.id !== revokeId));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to revoke key");
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-medium mb-1">API keys</h1>
      <p className="text-text-secondary text-sm mb-8">
        Keys are shown once at creation and never again — copy them down immediately.
      </p>

      <div className="p-5 rounded-md bg-bg-surface border border-border mb-8">
        <label className="text-sm text-text-secondary block mb-2">Create a new key</label>
        <div className="flex gap-2">
          <select
            value={role}
            onChange={(e) => setRole(e.target.value as typeof role)}
            className="px-3 py-2 rounded-sm bg-bg border border-border text-sm"
          >
            <option value="admin">admin</option>
            <option value="agent">agent</option>
            <option value="viewer">viewer</option>
          </select>
          <button
            onClick={handleCreate}
            disabled={loading}
            className="px-4 py-2 rounded-sm bg-accent-blue text-bg text-sm font-medium hover:bg-accent-blue/90 transition-colors disabled:opacity-50"
          >
            {loading ? "Creating…" : "Create key"}
          </button>
        </div>
      </div>

      {error && <p className="text-sm text-status-red mb-4">{error}</p>}

      <div className="space-y-3 mb-8">
        {created.map((k) => (
          <div key={k.id} className="p-4 rounded-md bg-bg-surface border border-border">
            <div className="flex items-center justify-between mb-2">
              <span className="text-xs font-mono text-text-muted">{k.id}</span>
              <span className="status-pill status-running">{k.role}</span>
            </div>
            <p className="font-mono text-sm break-all bg-bg p-2 rounded-sm border border-border">
              {k.plaintext_key}
            </p>
            <p className="text-xs text-status-amber mt-2">{k.warning}</p>
          </div>
        ))}
      </div>

      <form onSubmit={handleRevoke} className="p-5 rounded-md bg-bg-surface border border-border">
        <label className="text-sm text-text-secondary block mb-2">Revoke a key by ID</label>
        <div className="flex gap-2">
          <input
            required
            value={revokeId}
            onChange={(e) => setRevokeId(e.target.value)}
            placeholder="job_... (key id)"
            className="flex-1 px-3 py-2 rounded-sm bg-bg border border-border focus:border-accent-blue outline-none text-sm font-mono"
          />
          <button className="px-4 py-2 rounded-sm border border-status-red/30 text-status-red text-sm font-medium hover:bg-status-red/5 transition-colors">
            Revoke
          </button>
        </div>
      </form>
    </div>
  );
}