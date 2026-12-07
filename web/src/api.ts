export interface Shop {
  slug: string;
  name: string;
  address: string;
  phone: string;
}
export interface Vehicle {
  id?: number;
  model: string;
  registered: string;
  km: number;
  price: number;
  notes: string;
  photos: string[];
  status: string;
}
export interface Booking {
  id: string;
  vehicle: number;
  model: string;
  contact: string;
  phone: string;
  arrival: string;
  status: string;
  address: string;
}
export const labels: Record<string, string> = {
  draft: "草稿",
  published: "在售",
  offline: "已下架",
  pending: "待确认",
  confirmed: "已确认",
  arrived: "已到店",
  cancelled: "已取消",
};
export const money = (n: number) =>
  (n / 10000).toLocaleString("zh-CN", { maximumFractionDigits: 4 });
export const dateTime = (s: string) =>
  new Date(s).toLocaleString("zh-CN", { hour12: false });
export async function request(
  path: string,
  init: RequestInit = {},
): Promise<Response> {
  const h = new Headers(init.headers);
  const token = sessionStorage.getItem("garage-token");
  if (token) h.set("Authorization", "Bearer " + token);
  if (typeof init.body === "string") h.set("Content-Type", "application/json");
  const r = await fetch("/api" + path, { ...init, headers: h });
  if (!r.ok) {
    const data = await r.json().catch(() => ({}));
    if (r.status === 401 && token)
      window.dispatchEvent(new Event("session-expired"));
    throw new Error(data.error || "请求失败，请刷新后重试");
  }
  return r;
}
export async function api<T>(
  path: string,
  method = "GET",
  data?: unknown,
): Promise<T> {
  const r = await request(path, {
    method,
    body: data === undefined ? undefined : JSON.stringify(data),
  });
  return r.json();
}
