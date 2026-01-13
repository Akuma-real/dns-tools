const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api';

export interface DNSProvider {
  id: number;
  name: string;
  type: string;
  config: string;
  created_at: string;
}

export interface Certificate {
  id: number;
  domain: string;
  provider_id: number;
  cert: string;
  key: string;
  expire_at: string;
  auto_renew: boolean;
  created_at: string;
}

export const api = {
  async getProviders(): Promise<DNSProvider[]> {
    const res = await fetch(`${API_BASE}/providers`);
    return res.json();
  },

  async createProvider(data: Partial<DNSProvider>): Promise<DNSProvider> {
    const res = await fetch(`${API_BASE}/providers`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    return res.json();
  },

  async deleteProvider(id: number): Promise<void> {
    await fetch(`${API_BASE}/providers/${id}`, { method: 'DELETE' });
  },

  async getCerts(): Promise<Certificate[]> {
    const res = await fetch(`${API_BASE}/certs`);
    return res.json();
  },

  async issueCert(data: { domain: string; provider_id: number; auto_renew: boolean }): Promise<void> {
    await fetch(`${API_BASE}/certs`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
  },

  async deleteCert(id: number): Promise<void> {
    await fetch(`${API_BASE}/certs/${id}`, { method: 'DELETE' });
  },
};
