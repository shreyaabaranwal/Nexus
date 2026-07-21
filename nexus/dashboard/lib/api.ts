const BASE = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";

function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("nexus_token");
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken();
  const res = await fetch(`${BASE}${path}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(body.error || `Request failed with ${res.status}`);
  }
  if (res.status === 204) return {} as T;
  return res.json();
}

// ---- Types matching real backend responses ----
export interface AuthResponse {
  token: string;
  user: { id: string; email: string; role: string };
}
export interface Organization {
  ID: string;
  Name: string;
  PlanTier: string;
  StripeCustomerID: string;
  CreatedAt: string;
}
export interface Invoice {
  organization_id: string;
  plan_tier: string;
  period_start: string;
  period_end: string;
  job_count: number;
  total_duration_ms: number;
  total_cpu_seconds: number;
  cost_cents: number;
}
export interface Session {
  ID: string;
  TenantID: string;
  WorkspaceID: string;
  State: "CREATED" | "RUNNING" | "STOPPED" | "DELETED";
  ContainerID: string;
  CreatedAt: string;
  UpdatedAt: string;
}
export interface CreateJobResponse {
  job_id: string;
  status: string;
  watch_url: string;
}
export interface JobRecord {
  ID: string;
  Status: "running" | "completed" | "failed";
  Result?: { ExitCode: number; Stdout: string; Stderr: string; DurationMS: number; Truncated: boolean };
  Error?: string;
}
export interface CreateAPIKeyResponse {
  id: string;
  plaintext_key: string;
  role: string;
  warning: string;
}

// ---- Auth ----
export const signup = (email: string, password: string, organization_id: string) =>
  request<AuthResponse>("/v1/auth/signup", { method: "POST", body: JSON.stringify({ email, password, organization_id }) });

export const login = (email: string, password: string) =>
  request<AuthResponse>("/v1/auth/login", { method: "POST", body: JSON.stringify({ email, password }) });

// ---- Organizations ----
export const createOrganization = (name: string, email: string) =>
  request<Organization>("/v1/organizations", { method: "POST", body: JSON.stringify({ name, email }) });

export const getOrganization = (orgID: string) =>
  request<Organization>(`/v1/organizations/${orgID}`);

export const getInvoice = (orgID: string) =>
  request<Invoice>(`/v1/organizations/${orgID}/invoice`);

export const chargeInvoice = (orgID: string) =>
  request<{ stripe_invoice_id: string; cost_cents: number; status: string }>(
    `/v1/organizations/${orgID}/invoice/charge`,
    { method: "POST" }
  );

// ---- API Keys ----
export const createAPIKey = (role: "admin" | "agent" | "viewer") =>
  request<CreateAPIKeyResponse>("/v1/api-keys", { method: "POST", body: JSON.stringify({ role }) });

export const revokeAPIKey = (keyID: string) =>
  request<{ status: string }>(`/v1/api-keys/${keyID}`, { method: "DELETE" });

// ---- Workspaces ----
export const createWorkspace = (workspace_id: string) =>
  request<Session>("/v1/workspaces", { method: "POST", body: JSON.stringify({ workspace_id }) });

export const getWorkspace = (id: string) => request<Session>(`/v1/workspaces/${id}`);

export const deleteWorkspace = (id: string) =>
  request<Session>(`/v1/workspaces/${id}`, { method: "DELETE" });

// ---- Jobs ----
export const createJob = (workspaceID: string, command: string[]) =>
  request<CreateJobResponse>(`/v1/workspaces/${workspaceID}/jobs`, {
    method: "POST",
    body: JSON.stringify({ command }),
  });

export const getJob = (workspaceID: string, jobID: string) =>
  request<JobRecord>(`/v1/workspaces/${workspaceID}/jobs/${jobID}`);

export function terminalSocketURL(jobID: string): string {
  const wsBase = BASE.replace("http", "ws");
  return `${wsBase}/ws/jobs/${jobID}/terminal`;
}

export { getToken };
export function setToken(token: string) {
  localStorage.setItem("nexus_token", token);
}
export function clearToken() {
  localStorage.removeItem("nexus_token");
}