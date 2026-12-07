import { ref } from "vue";
export const origin = (
  import.meta.env.VITE_API_ORIGIN || "http://127.0.0.1:8080"
).replace(/\/$/, "");
const tokenKey = "garage-session";
export const signedIn = () => Boolean(uni.getStorageSync(tokenKey));
const headers = () => ({
  Authorization: "Bearer " + (uni.getStorageSync(tokenKey) || ""),
});
export const labels = {
  draft: "草稿",
  published: "在售",
  offline: "已下架",
  pending: "待确认",
  confirmed: "已确认",
  arrived: "已到店",
  cancelled: "已取消",
};
export const photo = (p) => (p ? origin + p : "");
export const price = (n) => String(Number((n / 10000).toFixed(4))) + " 万元";
export function timeText(s) {
  const d = new Date(s),
    pad = (n) => String(n).padStart(2, "0");
  return (
    d.getFullYear() +
    "-" +
    pad(d.getMonth() + 1) +
    "-" +
    pad(d.getDate()) +
    " " +
    pad(d.getHours()) +
    ":" +
    pad(d.getMinutes())
  );
}
export function api(path, method = "GET", data) {
  return new Promise((resolve, reject) =>
    uni.request({
      url: origin + "/api" + path,
      method,
      data,
      header: headers(),
      success: (r) => {
        if (r.statusCode === 401) uni.removeStorageSync(tokenKey);
        if (r.statusCode >= 200 && r.statusCode < 300) resolve(r.data);
        else reject(Error(r.data?.error || "请求失败，请重试"));
      },
      fail: () => reject(Error("连接失败，请检查服务地址和网络")),
    }),
  );
}
function choose(items) {
  return new Promise((resolve) =>
    uni.showActionSheet({
      itemList: items,
      success: (r) => resolve(r.tapIndex),
      fail: () => resolve(-1),
    }),
  );
}
export async function login() {
  if (signedIn()) return true;
  const settings = await api("/settings");
  const options = [];
  if (settings.wechat) options.push(["wx", "微信登录"]);
  if (settings.demo)
    options.push(["buyer", "本地演示 · 买家"], ["employee", "本地演示 · 员工"]);
  if (!options.length) throw Error("尚未配置微信登录");
  const index =
    options.length === 1 ? 0 : await choose(options.map((i) => i[1]));
  if (index < 0) return false;
  const mode = options[index][0];
  let session;
  if (mode === "wx") {
    const code = await new Promise((resolve, reject) =>
      uni.login({
        provider: "weixin",
        success: (r) =>
          r.code ? resolve(r.code) : reject(Error("缺少微信凭证")),
        fail: () => reject(Error("微信登录失败")),
      }),
    );
    session = await api("/auth/wechat", "POST", { code });
  } else {
    session = await api("/auth/demo", "POST", { persona: mode });
  }
  uni.setStorageSync(tokenKey, session.token);
  return true;
}
export async function logout() {
  try {
    await api("/logout", "POST");
  } finally {
    uni.removeStorageSync(tokenKey);
  }
}
export function task() {
  const busy = ref(false),
    error = ref("");
  async function run(fn) {
    if (busy.value) return;
    busy.value = true;
    error.value = "";
    try {
      await fn();
    } catch (e) {
      error.value = e.message || "操作失败，请重试";
    } finally {
      busy.value = false;
    }
  }
  return { busy, error, run };
}
export const prefix = (s) => "/shops/" + encodeURIComponent(s) + "/";
export function path(page, shop, id) {
  return (
    "/pages/" +
    page +
    "/index?shop=" +
    encodeURIComponent(shop) +
    (id ? "&id=" + encodeURIComponent(id) : "")
  );
}
export const go = (page, shop, id) =>
  uni.navigateTo({ url: path(page, shop, id) });
export const toast = (title) => uni.showToast({ title, icon: "none" });
export function upload(shop, p) {
  return new Promise((resolve, reject) =>
    uni.uploadFile({
      url: origin + "/api" + prefix(shop) + "manage/photos",
      filePath: p,
      name: "photo",
      header: headers(),
      success: (r) => {
        try {
          const b = JSON.parse(r.data);
          if (r.statusCode !== 200) throw Error(b.error || "上传失败");
          resolve(b.url);
        } catch (e) {
          reject(e);
        }
      },
      fail: () => reject(Error("照片上传失败，请重试")),
    }),
  );
}
