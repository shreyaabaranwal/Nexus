"use client";

import { useState } from "react";
import Link from "next/link";
import { createWorkspace, Session } from "@/lib/api";
import { StatusPill } from "@/components/StatusPill";

export default function WorkspacesPage() {
  const [workspaceId, setWorkspaceId] = useState("");
  const [workspaces, setWorkspaces] = useState<Session[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const sess = await createWorkspace(workspaceId);
      setWorkspaces((prev) => [sess, ...prev]);
      setWorkspaceId("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create workspace");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div>
      <h1 className="text-2xl font-medium mb-1">Workspaces</h1>
      <p className="text-text-secondary text-sm mb-8">
        Created here; not yet listable in bulk — this session tracks what you've created.
      </p>

      <form onSubmit={handleCreate} className="flex gap-2 mb-8">
        <input
          required
          value={workspaceId}
          onChange={(e) => setWorkspaceId(e.target.value)}
          placeholder="workspace-name"
          className="flex-1 max-w-xs px-3 py-2 rounded-sm bg-bg-surface border border-border focus:border-accent-blue outline-none text-sm font-mono"
        />
        <button
          disabled={loading}
          className="px-4 py-2 rounded-sm bg-accent-blue text-bg text-sm font-medium hover:bg-accent-blue/90 transition-colors disabled:opacity-50"
        >
          {loading ? "Creating…" : "Create workspace"}
        </button>
      </form>

      {error && <p className="text-sm text-status-red mb-4">{error}</p>}

      <div className="space-y-2">
        {workspaces.length === 0 && (
          <p className="text-sm text-text-muted">No workspaces created this session yet.</p>
        )}
        {workspaces.map((ws) => (
          <Link
            key={ws.ID}
            href={`/dashboard/workspaces/${ws.ID}`}
            className="flex items-center justify-between p-4 rounded-md bg-bg-surface border border-border hover:border-border-strong transition-colors"
          >
            <div>
              <p className="text-sm font-medium">{ws.WorkspaceID}</p>
              <p className="text-xs text-text-muted font-mono mt-0.5">{ws.ID}</p>
            </div>
            <StatusPill status={ws.State} />
          </Link>
        ))}
      </div>
    </div>
  );
}