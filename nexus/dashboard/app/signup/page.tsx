"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { signup, createOrganization } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

export default function SignupPage() {
  const [orgName, setOrgName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const router = useRouter();
  const { setSession } = useAuth();

  // NOTE: creating an organization requires an authenticated request in
  // the real API (admin-only endpoint), which is a chicken-and-egg
  // problem for a brand new user. This flow assumes an org already
  // exists and the user provides its ID — a real onboarding flow would
  // need a dedicated "first admin creates org + account together"
  // endpoint, which doesn't exist yet server-side.
  const [organizationId, setOrganizationId] = useState("");

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await signup(email, password, organizationId);
      setSession(res.token);
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Signup failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen flex items-center justify-center px-6">
      <div className="w-full max-w-sm">
        <h1 className="text-2xl font-medium mb-1">Create an account</h1>
        <p className="text-sm text-text-secondary mb-8">
          You'll need an existing organization ID to join it.
        </p>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="text-sm text-text-secondary block mb-1.5">Organization ID</label>
            <input
              required
              value={organizationId}
              onChange={(e) => setOrganizationId(e.target.value)}
              className="w-full px-3 py-2 rounded-sm bg-bg-surface border border-border focus:border-accent-blue outline-none text-sm font-mono"
              placeholder="org_..."
            />
          </div>
          <div>
            <label className="text-sm text-text-secondary block mb-1.5">Email</label>
            <input
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full px-3 py-2 rounded-sm bg-bg-surface border border-border focus:border-accent-blue outline-none text-sm"
              placeholder="you@company.com"
            />
          </div>
          <div>
            <label className="text-sm text-text-secondary block mb-1.5">Password</label>
            <input
              type="password"
              required
              minLength={8}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full px-3 py-2 rounded-sm bg-bg-surface border border-border focus:border-accent-blue outline-none text-sm"
              placeholder="At least 8 characters"
            />
          </div>

          {error && <p className="text-sm text-status-red">{error}</p>}

          <button
            type="submit"
            disabled={loading}
            className="w-full py-2.5 rounded-sm bg-accent-blue text-bg font-medium text-sm hover:bg-accent-blue/90 transition-colors disabled:opacity-50"
          >
            {loading ? "Creating account…" : "Create account"}
          </button>
        </form>

        <p className="mt-6 text-sm text-text-secondary text-center">
          Already have an account?{" "}
          <Link href="/login" className="text-accent-blue hover:underline">
            Log in
          </Link>
        </p>
      </div>
    </main>
  );
}