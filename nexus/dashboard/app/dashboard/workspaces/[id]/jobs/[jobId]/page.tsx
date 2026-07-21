"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { getJob, JobRecord } from "@/lib/api";
import { StatusPill } from "@/components/StatusPill";
import { LiveTerminal } from "@/components/Terminal";

export default function JobDetail() {
  const { id, jobId } = useParams<{ id: string; jobId: string }>();
  const [job, setJob] = useState<JobRecord | null>(null);

  useEffect(() => {
    let interval: ReturnType<typeof setInterval>;
    async function poll() {
      try {
        const rec = await getJob(id, jobId);
        setJob(rec);
        if (rec.Status !== "running") clearInterval(interval);
      } catch {
        // job not found yet, keep polling briefly
      }
    }
    poll();
    interval = setInterval(poll, 1500);
    return () => clearInterval(interval);
  }, [id, jobId]);

  return (
    <div>
      <div className="flex items-center justify-between mb-1">
        <h1 className="text-xl font-mono">{jobId}</h1>
        {job && <StatusPill status={job.Status} />}
      </div>
      <p className="text-xs text-text-muted mb-8">Workspace: {id}</p>

      <div className="mb-6">
        <p className="text-sm text-text-secondary mb-2">Live output</p>
        <LiveTerminal jobId={jobId} active={job?.Status === "running"} />
      </div>

      {job?.Status !== "running" && job?.Result && (
        <div className="grid grid-cols-3 gap-4 mb-6">
          <ResultStat label="Exit code" value={job.Result.ExitCode} highlight={job.Result.ExitCode !== 0} />
          <ResultStat label="Duration" value={`${job.Result.DurationMS}ms`} />
          <ResultStat label="Truncated" value={job.Result.Truncated ? "Yes" : "No"} />
        </div>
      )}

      {job?.Status === "failed" && (
        <p className="text-sm text-status-red p-4 rounded-md bg-status-red/5 border border-status-red/20">
          {job.Error}
        </p>
      )}

      {job?.Result && (job.Result.Stdout || job.Result.Stderr) && (
        <div className="space-y-3">
          {job.Result.Stdout && (
            <div>
              <p className="text-xs text-text-secondary mb-1.5">stdout</p>
              <pre className="p-3 rounded-md bg-bg-surface border border-border text-xs font-mono overflow-x-auto">
                {job.Result.Stdout}
              </pre>
            </div>
          )}
          {job.Result.Stderr && (
            <div>
              <p className="text-xs text-text-secondary mb-1.5">stderr</p>
              <pre className="p-3 rounded-md bg-bg-surface border border-status-red/20 text-xs font-mono overflow-x-auto text-status-red">
                {job.Result.Stderr}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function ResultStat({ label, value, highlight }: { label: string; value: string | number; highlight?: boolean }) {
  return (
    <div className="p-4 rounded-md bg-bg-surface border border-border">
      <p className="text-xs text-text-secondary mb-1">{label}</p>
      <p className={`text-lg font-mono font-medium ${highlight ? "text-status-red" : ""}`}>{value}</p>
    </div>
  );
}