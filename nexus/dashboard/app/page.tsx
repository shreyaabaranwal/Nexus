"use client";

import { motion } from "framer-motion";
import Link from "next/link";
import { ArrowRight, Shield, Terminal as TerminalIcon, Activity, Layers } from "lucide-react";

const fadeUp = {
  initial: { opacity: 0, y: 16 },
  whileInView: { opacity: 1, y: 0 },
  viewport: { once: true, margin: "-80px" },
  transition: { duration: 0.5, ease: "easeOut" },
};

export default function Landing() {
  return (
    <main>
      <nav className="max-w-6xl mx-auto flex items-center justify-between px-6 py-6">
        <span className="font-mono text-sm tracking-tight">NEXUS</span>
        <div className="flex items-center gap-4 text-sm text-text-secondary">
          <Link href="/login" className="hover:text-text-primary transition-colors">
            Log in
          </Link>
          <Link
            href="/signup"
            className="px-4 py-2 rounded-sm bg-accent-blue text-bg font-medium hover:bg-accent-blue/90 transition-colors"
          >
            Get started
          </Link>
        </div>
      </nav>

      {/* Hero */}
      <section className="max-w-4xl mx-auto px-6 pt-20 pb-24 text-center">
        <motion.h1
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6 }}
          className="text-5xl md:text-6xl font-medium tracking-tight leading-[1.1]"
        >
          A secure runtime for
          <br />
          <span className="text-accent-blue">AI-generated code</span>
        </motion.h1>
        <motion.p
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6, delay: 0.1 }}
          className="mt-6 text-lg text-text-secondary max-w-2xl mx-auto"
        >
          Sandboxed execution, policy enforcement, and full observability — so your agents can run
          code without touching your infrastructure.
        </motion.p>
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6, delay: 0.2 }}
          className="mt-10 flex items-center justify-center gap-4"
        >
          <Link
            href="/signup"
            className="px-5 py-3 rounded-sm bg-accent-blue text-bg font-medium flex items-center gap-2 hover:bg-accent-blue/90 transition-colors"
          >
            Get started <ArrowRight size={16} />
          </Link>
          <a
            href="#architecture"
            className="px-5 py-3 rounded-sm border border-border-strong text-text-primary hover:border-accent-blue/50 transition-colors"
          >
            See how it works
          </a>
        </motion.div>
      </section>

      {/* Airgap architecture — signature section */}
      <section id="architecture" className="max-w-5xl mx-auto px-6 py-24 border-t border-border">
        <motion.div {...fadeUp} className="text-center mb-16">
          <p className="text-sm font-mono text-accent-purple mb-2">Architecture</p>
          <h2 className="text-3xl font-medium tracking-tight">Security through separation, not prompts</h2>
          <p className="mt-3 text-text-secondary max-w-xl mx-auto">
            Every request crosses a hard architectural boundary before it ever touches a container.
          </p>
        </motion.div>

        <motion.div {...fadeUp} className="relative">
          <div className="grid grid-cols-1 md:grid-cols-5 gap-3 items-stretch">
            {[
              { label: "Human world", desc: "REST API, dashboard" },
              { label: "Ambassador", desc: "Auth, routing only" },
              { label: "AIRGAP", desc: "Hard boundary", accent: true },
              { label: "AI world", desc: "Planner, coordinator" },
              { label: "Execution", desc: "Sandboxed container" },
            ].map((box, i) => (
              <div
                key={box.label}
                className={`rounded-md p-4 border ${
                  box.accent
                    ? "border-accent-purple bg-accent-purple/5"
                    : "border-border bg-bg-surface"
                }`}
              >
                <p className={`text-xs font-mono mb-1 ${box.accent ? "text-accent-purple" : "text-text-muted"}`}>
                  0{i + 1}
                </p>
                <p className="font-medium text-sm">{box.label}</p>
                <p className="text-xs text-text-secondary mt-1">{box.desc}</p>
              </div>
            ))}
          </div>
          <motion.div
            className="absolute top-1/2 left-0 w-3 h-3 rounded-full bg-accent-blue -translate-y-1/2"
            animate={{ left: ["0%", "100%"] }}
            transition={{ duration: 3, repeat: Infinity, ease: "linear" }}
          />
        </motion.div>
      </section>

      {/* Features grid — only real, proven capabilities */}
      <section className="max-w-5xl mx-auto px-6 py-24 border-t border-border">
        <motion.h2 {...fadeUp} className="text-3xl font-medium tracking-tight text-center mb-16">
          Built for real workloads
        </motion.h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          {[
            {
              icon: Shield,
              title: "Policy-enforced sandboxing",
              desc: "Seccomp profiles, non-root execution, read-only filesystems, and per-agent-type command policies — enforced before any container is touched.",
            },
            {
              icon: TerminalIcon,
              title: "Live execution streaming",
              desc: "Watch job output in real time over WebSocket, or poll for results asynchronously — your choice.",
            },
            {
              icon: Activity,
              title: "Real CPU-based billing",
              desc: "Usage is metered from actual Docker CPU stats, not wall-clock time — you're billed for compute, not idle wait.",
            },
            {
              icon: Layers,
              title: "Distributed coordination",
              desc: "Redis-backed queue with delayed retries and dead-letter handling for resilient, asynchronous task execution.",
            },
          ].map((f) => (
            <motion.div key={f.title} {...fadeUp} className="p-6 rounded-md border border-border bg-bg-surface">
              <f.icon size={20} className="text-accent-blue mb-3" />
              <h3 className="font-medium mb-2">{f.title}</h3>
              <p className="text-sm text-text-secondary">{f.desc}</p>
            </motion.div>
          ))}
        </div>
      </section>

      <footer className="max-w-6xl mx-auto px-6 py-12 border-t border-border flex items-center justify-between text-sm text-text-muted">
        <span className="font-mono">NEXUS</span>
        <span>© 2026</span>
      </footer>
    </main>
  );
}