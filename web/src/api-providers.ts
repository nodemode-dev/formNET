import { api, SessionError } from './api.ts';
import { authHeaders } from './session.ts';

/** The language model providers (CONTRACTS.md C2) and the assistant's turn: internal/providers on the server, which
 *  keeps the keys in the key store and is the only one that sends them, to the chosen provider and nowhere else. */
export interface ProviderEntry { id: string; kind: 'preset' | 'custom'; name: string; base_url: string; model: string; key_ref: string }
export interface Preset { id: string; name: string; base_url: string; local: boolean }
export interface ProvidersState {
  providers: { active: string; list: ProviderEntry[] };
  assistant: { enabled: boolean };
  presets: Preset[];
  keys: { store: string; backend: string };
  has_key: Record<string, boolean>;
  error: string;
}
export interface ToolCall { id: string; name: string; arguments: string }
export interface Turn { role: 'user' | 'assistant' | 'tool'; content: string; tool_calls?: ToolCall[]; tool_call_id?: string }
export interface Tool { name: string; description: string; parameters?: unknown }
export interface Reply { text: string; tool_calls: ToolCall[]; provider: string; model: string }

export class ProviderError extends Error {}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { ...authHeaders(), ...(body === undefined ? {} : { 'Content-Type': 'application/json' }) };
  const res = await fetch(location.origin + path, { method, credentials: 'omit', headers, ...(body === undefined ? {} : { body: JSON.stringify(body) }) });
  if (res.status === 401) {
    void api.status().catch(() => undefined);
    throw new SessionError();
  }
  const said = (await res.json().catch(() => ({}))) as { error?: string };
  if (!res.ok) throw new ProviderError(said.error ?? `${path}: ${res.status}`);
  return said as T;
}

export const providersApi = {
  get: () => call<ProvidersState>('GET', '/api/providers'),
  save: (providers: ProvidersState['providers'], assistant: ProvidersState['assistant']) => call<ProvidersState>('PUT', '/api/providers', { providers, assistant }),
  setKey: (id: string, key: string) => call<ProvidersState>('PUT', `/api/providers/${encodeURIComponent(id)}/key`, { key }),
  models: (id: string) => call<{ models: Array<{ id: string; messages: boolean }> }>('GET', `/api/providers/${encodeURIComponent(id)}/models`),
  turn: (messages: Turn[], tools: Tool[]) => call<Reply>('POST', '/api/assistant', { messages, tools }),
};

/** Tells every part of the window that shows the providers that they changed. */
export const PROVIDERS_EVENT = 'formnet:providers';
export const providersChanged = (s: ProvidersState): void => { document.dispatchEvent(new CustomEvent<ProvidersState>(PROVIDERS_EVENT, { detail: s })); };
