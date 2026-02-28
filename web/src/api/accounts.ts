import client from './client';

// ---- 类型定义 ----

export interface FieldDef {
  name: string;
  label: string;
  type: 'text' | 'password' | 'textarea' | 'file';
  required: boolean;
  placeholder: string;
  help_text: string;
}

export interface AuthMethod {
  type: 'qrcode' | 'password' | 'cookie' | 'apikey';
  label: string;
  fields: FieldDef[];
  description: string;
}

export interface ProviderMeta {
  name: string;
  type: string;
  display_name: string;
  icon: string;
  auth_methods: AuthMethod[];
  description: string;
}

export interface Account {
  id: number;
  provider_type: string;
  name: string;
  status: 'active' | 'pending' | 'expired';
  created_at: string;
  updated_at: string;
}

interface ApiResp<T> {
  code: number;
  message: string;
  data: T;
}

// ---- API 调用 ----

export async function listProviders(): Promise<ProviderMeta[]> {
  const resp = await client.get<ApiResp<ProviderMeta[]>>('/providers');
  return resp.data.data ?? [];
}

export async function listAccounts(): Promise<Account[]> {
  const resp = await client.get<ApiResp<Account[]>>('/accounts');
  return resp.data.data ?? [];
}

export async function createAccount(params: {
  provider_type: string;
  name: string;
  credentials: Record<string, string>;
}): Promise<Account> {
  const resp = await client.post<ApiResp<Account>>('/accounts', params);
  if (resp.data.code !== 200) throw new Error(resp.data.message);
  return resp.data.data;
}

export async function updateAccount(
  id: number,
  params: { name?: string; credentials?: Record<string, string>; status?: string },
): Promise<Account> {
  const resp = await client.put<ApiResp<Account>>(`/accounts/${id}`, params);
  if (resp.data.code !== 200) throw new Error(resp.data.message);
  return resp.data.data;
}

export async function deleteAccount(id: number): Promise<void> {
  const resp = await client.delete<ApiResp<null>>(`/accounts/${id}`);
  if (resp.data.code !== 200) throw new Error(resp.data.message);
}

export async function testConnection(id: number): Promise<string> {
  const resp = await client.post<ApiResp<{ message: string }>>(`/accounts/${id}/test`);
  if (resp.data.code !== 200) throw new Error(resp.data.message);
  return resp.data.data.message;
}

export async function startQRLogin(providerType: string): Promise<string> {
  const resp = await client.post<ApiResp<{ session_id: string }>>('/accounts/qr/start', {
    provider_type: providerType,
  });
  if (resp.data.code !== 200) throw new Error(resp.data.message);
  return resp.data.data.session_id;
}

/** 创建 SSE 连接监听扫码状态 */
export function connectQRStatus(
  sessionId: string,
  onEvent: (event: string, data: Record<string, string>) => void,
  onError: (err: Event) => void,
): EventSource {
  const token = localStorage.getItem('cloudlink_token') ?? '';
  // EventSource 不支持自定义 header，通过 query 传 token
  const baseURL = 'http://localhost:5247/api/v1';
  const es = new EventSource(`${baseURL}/accounts/qr/status/${sessionId}?token=${token}`);

  const events = ['qr_ready', 'scanning', 'confirmed', 'success', 'expired', 'error'];
  for (const evt of events) {
    es.addEventListener(evt, (e: MessageEvent) => {
      try {
        onEvent(evt, JSON.parse(e.data));
      } catch {
        onEvent(evt, { message: e.data });
      }
    });
  }
  es.onerror = onError;
  return es;
}
