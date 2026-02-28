import client from './client';

// ---- 类型定义 ----

export interface CreateShareParams {
  account_id: number;
  file_ids: string[];
  password?: string;
  expire_days?: number;
  description?: string;
}

export interface ShareRecord {
  id: number;
  account_id: number;
  provider_type: string;
  file_ids: string;
  share_url: string;
  share_pwd: string;
  expiration: string | null;
  created_at: string;
}

interface ApiResp<T> {
  code: number;
  message: string;
  data: T;
}

// ---- API 调用 ----

export async function createShare(params: CreateShareParams): Promise<ShareRecord> {
  const resp = await client.post<ApiResp<ShareRecord>>('/shares', params);
  if (resp.data.code !== 200) throw new Error(resp.data.message);
  return resp.data.data;
}

export interface ListSharesParams {
  page?: number;
  page_size?: number;
  provider_type?: string;
  account_id?: number;
}

export interface ListSharesResult {
  items: ShareRecord[];
  total: number;
  page: number;
  page_size: number;
}

export async function listShares(params?: ListSharesParams): Promise<ListSharesResult> {
  const resp = await client.get<ApiResp<ListSharesResult>>('/shares', { params });
  if (resp.data.code !== 200) throw new Error(resp.data.message);
  return resp.data.data;
}
