"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { login } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const router = useRouter();
  const { setSession } = useAuth();

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await login(email, password);
      setSession(res.token);
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen flex items-center justify-center px-6">
      <div className="w-full max-w-sm">
        <h1 className="text-2xl font-medium mb-1">Log in</h1>
        <p className="text-sm text-text-secondary mb-8">Access your NEXUS dashboard.</p>

        <form onSubmit={handleSubmit} className="space-y-4">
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
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full px-3 py-2 rounded-sm bg-bg-surface border border-border focus:border-accent-blue outline-none text-sm"
              placeholder="••••••••"
            />
          </div>

          {error && <p className="text-sm text-status-red">{error}</p>}

          <button
            type="submit"
            disabled={loading}
            className="w-full py-2.5 rounded-sm bg-accent-blue text-bg font-medium text-sm hover:bg-accent-blue/90 transition-colors disabled:opacity-50"
          >
            {loading ? "Logging in…" : "Log in"}
          </button>
        </form>

        <p className="mt-6 text-sm text-text-secondary text-center">
          Don't have an account?{" "}
          <Link href="/signup" className="text-accent-blue hover:underline">
            Sign up
          </Link>
        </p>
      </div>
    </main>
  );
}