"use client";

import { useEffect } from "react";
import { useRouter, usePathname } from "next/navigation";
import Link from "next/link";
import { useAuth } from "@/lib/auth-context";
import { LayoutDashboard, Boxes, Key, Receipt, LogOut } from "lucide-react";

const navItems = [
  { href: "/dashboard", label: "Overview", icon: LayoutDashboard },
  { href: "/dashboard/workspaces", label: "Workspaces", icon: Boxes },
  { href: "/dashboard/api-keys", label: "API keys", icon: Key },
  { href: "/dashboard/billing", label: "Billing", icon: Receipt },
];

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, logout, organizationID, role } = useAuth();
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    const token = typeof window !== "undefined" ? localStorage.getItem("nexus_token") : null;
    if (!token) router.push("/login");
  }, [router]);

  return (
    <div className="min-h-screen flex">
      <aside className="w-60 border-r border-border flex flex-col p-4">
        <span className="font-mono text-sm px-2 py-3">NEXUS</span>
        <nav className="flex-1 space-y-1 mt-4">
          {navItems.map((item) => {
            const active = pathname === item.href;
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-2.5 px-2.5 py-2 rounded-sm text-sm transition-colors ${
                  active ? "bg-bg-surface text-text-primary" : "text-text-secondary hover:text-text-primary"
                }`}
              >
                <item.icon size={16} />
                {item.label}
              </Link>
            );
          })}
        </nav>
        <div className="border-t border-border pt-3 mt-3">
          <p className="text-xs text-text-muted px-2 mb-1 font-mono truncate">{organizationID}</p>
          <p className="text-xs text-text-muted px-2 mb-3">{role}</p>
          <button
            onClick={logout}
            className="flex items-center gap-2.5 px-2.5 py-2 rounded-sm text-sm text-text-secondary hover:text-status-red transition-colors w-full"
          >
            <LogOut size={16} />
            Log out
          </button>
        </div>
      </aside>
      <main className="flex-1 p-8">{children}</main>
    </div>
  );
}