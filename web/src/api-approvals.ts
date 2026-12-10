import { api, SessionError } from "./api.ts";
import { authHeaders } from "./session.ts";

/** A question FormNET asks before an agent changes the recording or the proxy or exports it (GET /api/approvals). */
export interface ApprovalRequest {
  id: string;
  action: "clear_flows" | "set_interception" | "set_passthrough" | "export_har";
  mode?: string;
  patterns?: string[];
  file_name?: string;
  filters?: Record<string, string>;
  flows?: number;
  client?: string;
  asked: string;
  deadline: string;
  offers?: string[];
}

/** The window's answers: deny, allow this call once, or allow this action until FormNET stops. */
export type ApprovalAnswer = "deny" | "once" | "always";

/** approval.asked carries the question; approval.done its outcome (approved, declined, timeout or withdrawn). */
export interface ApprovalEvent {
  type: "approval.asked" | "approval.done";
  id: string;
  pending?: ApprovalRequest;
  outcome?: string;
}

const base = location.origin;

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(base + path, {
    method,
    credentials: "omit",
    headers: body === undefined ? authHeaders() : { "Content-Type": "application/json", ...authHeaders() },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 401) {
    // The status route reports a lost session to the page the one way api.ts knows.
    void api.status().catch(() => undefined);
    throw new SessionError();
  }
  if (!res.ok) {
    const detail = (await res.json().catch(() => ({}))) as { error?: string };
    throw new Error(detail.error ?? `${path}: ${res.status}`);
  }
  return (await res.json()) as T;
}

export const approvalApi = {
  list: () => call<{ pending: ApprovalRequest[] | null; wait_seconds: number }>("GET", "/api/approvals"),
  answer: (id: string, answer: ApprovalAnswer) => call<{ outcome: string }>("POST", `/api/approvals/${encodeURIComponent(id)}`, { answer }),
};
