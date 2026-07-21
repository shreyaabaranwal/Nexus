"use client";

import { useEffect, useRef } from "react";
import { Terminal as XTerm } from "xterm";
import { FitAddon } from "xterm-addon-fit";
import "xterm/css/xterm.css";
import { terminalSocketURL } from "@/lib/api";

export function LiveTerminal({ jobId, active }: { jobId: string; active: boolean }) {
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<XTerm | null>(null);

  useEffect(() => {
    if (!containerRef.current || !active) return;

    const term = new XTerm({
      theme: { background: "#0A0A0C", foreground: "#F5F5F7" },
      fontFamily: "var(--font-jbmono), monospace",
      fontSize: 13,
      convertEol: true,
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(containerRef.current);
    fit.fit();
    termRef.current = term;

    // NOTE: this only shows output produced AFTER the socket connects —
    // see documented limitation: if the job already finished before this
    // component mounts, no historical replay is available here. The
    // parent page's polled result panel is the fallback in that case.
    const ws = new WebSocket(terminalSocketURL(jobId));
    ws.onmessage = (event) => term.write(event.data);
    ws.onerror = () => term.write("\r\n[connection error]\r\n");

    return () => {
      ws.close();
      term.dispose();
    };
  }, [jobId, active]);

  return <div ref={containerRef} className="rounded-md border border-border overflow-hidden" style={{ height: 300 }} />;
}