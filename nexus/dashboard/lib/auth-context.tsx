"use client";

import { createContext, useContext, useEffect, useState, ReactNode } from "react";
import { useRouter } from "next/navigation";
import { getToken, setToken, clearToken } from "./api";
import { decodeToken } from "./jwt";

interface AuthState {
  token: string | null;
  organizationID: string | null;
  role: string | null;
  isAuthenticated: boolean;
  logout: () => void;
  setSession: (token: string) => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setTok] = useState<string | null>(null);
  const [organizationID, setOrgID] = useState<string | null>(null);
  const [role, setRole] = useState<string | null>(null);
  const router = useRouter();

  useEffect(() => {
    const t = getToken();
    if (t) {
      const claims = decodeToken(t);
      setTok(t);
      setOrgID(claims?.organization_id || null);
      setRole(claims?.role || null);
    }
  }, []);

  function setSession(newToken: string) {
    setToken(newToken);
    const claims = decodeToken(newToken);
    setTok(newToken);
    setOrgID(claims?.organization_id || null);
    setRole(claims?.role || null);
  }

  function logout() {
    clearToken();
    setTok(null);
    setOrgID(null);
    setRole(null);
    router.push("/login");
  }

  return (
    <AuthContext.Provider
      value={{ token, organizationID, role, isAuthenticated: !!token, logout, setSession }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}