"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { getWorkspace, deleteWorkspace, createJob, Session } from "@/lib/api";
import { StatusPill } from "@/components/StatusPill";

export default function WorkspaceDetail() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [session, setSession] = useState<Session | null>(null);
  const [command, setCommand] = useState("");
  const [jobIds, setJobIds] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);

  useEffect(() => {
    getWorkspace(id).then(setSession).catch((e) => setError(e.message));
  }, [id]);

  async function handleRunJob(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const res = await createJob(id, command.trim().split(/\s+/));
      setJobIds((prev) => [res.job_id, ...prev]);
      setCommand("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to run job");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete() {
    try {
      await deleteWorkspace(id);
      router.push("/dashboard/workspaces");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete workspace");
    }
  }

  if (!session) return <p className="text-sm text-text-muted">Loading…</p>;

  return (
    <div>
      <div className="flex items-center justify-between mb-1">
        <h1 className="text-2xl font-medium">{session.WorkspaceID}</h1>
        <StatusPill status={session.State} />
      </div>
      <p className="text-xs text-text-muted font-mono mb-8">{session.ID}</p>

      {session.State !== "DELETED" && (
        <form onSubmit={handleRunJob} className="mb-8 p-5 rounded-md bg-bg-surface border border-border">
          <label className="text-sm text-text-secondary block mb-2">Run a job</label>
          <div className="flex gap-2">
            <input
              required
              value={command}
              onChange={(e) => setCommand(e.target.value)}
              placeholder='python -c "print(1)"'
              className="flex-1 px-3 py-2 rounded-sm bg-bg border border-border focus:border-accent-blue outline-none text-sm font-mono"
            />
            <button
              disabled={submitting}
              className="px-4 py-2 rounded-sm bg-accent-blue text-bg text-sm font-medium hover:bg-accent-blue/90 transition-colors disabled:opacity-50"
            >
              {submitting ? "Running…" : "Run"}
            </button>
          </div>
        </form>
      )}

      {error && <p className="text-sm text-status-red mb-4">{error}</p>}

      <div className="space-y-2 mb-8">
        {jobIds.length === 0 && <p className="text-sm text-text-muted">No jobs run yet in this session.</p>}
        {jobIds.map((jid) => (
          <Link
            key={jid}
            href={`/dashboard/workspaces/${id}/jobs/${jid}`}
            className="block p-3 rounded-md bg-bg-surface border border-border hover:border-border-strong transition-colors font-mono text-sm"
          >
            {jid}
          </Link>
        ))}
      </div>

      {session.State !== "DELETED" && (
        <div className="border-t border-border pt-6">
          {!showDeleteConfirm ? (
            <button
              onClick={() => setShowDeleteConfirm(true)}
              className="text-sm text-status-red hover:underline"
            >
              Delete workspace
            </button>
          ) : (
            <div className="flex items-center gap-3">
              <p className="text-sm">Delete this workspace? This can't be undone.</p>
              <button onClick={handleDelete} className="text-sm text-status-red font-medium hover:underline">
                Confirm delete
              </button>
              <button onClick={() => setShowDeleteConfirm(false)} className="text-sm text-text-secondary hover:underline">
                Cancel
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}