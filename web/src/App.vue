<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import VehicleEditor from "./VehicleEditor.vue";
import {
  api,
  request,
  labels,
  money,
  dateTime,
  type Shop,
  type Vehicle,
  type Booking,
} from "./api";
const username = ref(""),
  password = ref(""),
  shop = ref<Shop>(),
  cars = ref<Vehicle[]>([]),
  bookings = ref<Booking[]>([]);
const tab = ref("车源管理"),
  query = ref(""),
  filter = ref("all"),
  editor = ref<Vehicle>(),
  error = ref(""),
  busy = ref(false),
  loading = ref(true);
const demo = ref(false),
  wechat = ref(false),
  code = ref(""),
  qr = ref("");
const base = computed(() => "/shops/" + shop.value?.slug + "/manage/");
const shown = computed(() =>
  cars.value.filter(
    (v) =>
      (filter.value === "all" || v.status === filter.value) &&
      v.model.toLowerCase().includes(query.value.trim().toLowerCase()),
  ),
);
function change(t: string) {
  tab.value = t;
  error.value = "";
}
function clear() {
  sessionStorage.removeItem("garage-token");
  shop.value = undefined;
  editor.value = undefined;
  code.value = "";
  if (qr.value) URL.revokeObjectURL(qr.value);
  qr.value = "";
  cars.value = [];
  bookings.value = [];
  tab.value = "车源管理";
  query.value = "";
  filter.value = "all";
}
async function act(fn: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await fn();
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
async function refresh() {
  const b = base.value;
  const [v, a] = await Promise.all([
    api<Vehicle[]>(b + "vehicles"),
    api<Booking[]>(b + "bookings"),
  ]);
  // 请求发出后用户可能已退出或进入另一家车行；只把响应写回发起请求的店铺。
  if (b === base.value) {
    cars.value = v;
    bookings.value = a;
  }
}
async function restore() {
  const me = await api<{ shops: Shop[] }>("/me");
  if (!me.shops[0]) throw Error("该账号还没有管理店铺");
  shop.value = me.shops[0];
  await refresh();
}
async function login() {
  await act(async () => {
    const r = await api<{ token: string }>("/auth/admin", "POST", {
      username: username.value,
      password: password.value,
    });
    sessionStorage.setItem("garage-token", r.token);
    password.value = "";
    await restore();
  });
}
function pickDemo(slug: string) {
  username.value = slug;
  password.value = "GarageDemo2026!";
}
function newCar() {
  editor.value = {
    model: "",
    registered: "",
    km: 0,
    price: 0,
    notes: "",
    photos: [],
    status: "draft",
  };
}
function move(id: string, status: string) {
  act(async () => {
    await api(base.value + "bookings/" + id, "PATCH", { status });
    await refresh();
  });
}
function invite() {
  act(async () => {
    code.value = (
      await api<{ code: string }>(base.value + "invites", "POST")
    ).code;
  });
}
function showQR() {
  act(async () => {
    const data = await (await request(base.value + "shop-code")).blob();
    if (qr.value) URL.revokeObjectURL(qr.value);
    qr.value = URL.createObjectURL(data);
  });
}
function logout() {
  act(async () => {
    try {
      await api("/logout", "POST");
    } finally {
      clear();
    }
  });
}
onMounted(async () => {
  window.addEventListener("session-expired", clear);
  await act(async () => {
    const s = await api<{ demo: boolean; wechat: boolean }>("/settings");
    demo.value = s.demo;
    wechat.value = s.wechat;
    if (sessionStorage.getItem("garage-token")) await restore();
  });
  loading.value = false;
});
onUnmounted(() => window.removeEventListener("session-expired", clear));
</script>
<template>
  <div v-if="loading" class="loading">正在连接车行工作台…</div>
  <main v-else-if="!shop" class="login">
    <section class="poster">
      <div class="brand"><i>G</i>车序</div>
      <div class="poster-title">
        <h1>车商工作台</h1>
        <p>车源管理 / 看车预约</p>
      </div>
      <img :src="'/demo/golf.jpg'" alt="银色高尔夫演示车" />
    </section>
    <section class="login-form">
      <div>
        <h2>商家登录</h2>
        <p class="muted">使用车行账号进入管理后台</p>
        <form @submit.prevent="login">
          <label
            >车行账号<input
              autofocus
              v-model.trim="username"
              autocomplete="username"
              required /></label
          ><label
            >密码<input
              type="password"
              v-model="password"
              autocomplete="current-password"
              required
          /></label>
          <p v-if="error" class="error">{{ error }}</p>
          <button class="primary wide" :disabled="busy">进入工作台 →</button>
        </form>
        <div class="demo" v-if="demo">
          <small>填入本地演示账号</small>
          <div class="actions">
            <button class="sub" @click="pickDemo('qinghe')">青禾车行</button
            ><button class="sub" @click="pickDemo('yuanshan')">远山车行</button>
          </div>
        </div>
      </div>
    </section>
  </main>
  <div v-else class="shell">
    <aside>
      <div class="brand"><i>G</i>车序</div>
      <div class="shop-name">{{ shop.name }}</div>
      <nav>
        <button
          v-for="name in ['车源管理', '看车预约', '店铺设置']"
          :class="{ active: tab === name }"
          @click="change(name)"
          :key="name"
        >
          {{ name }}
        </button>
      </nav>
      <button class="exit" @click="logout">退出登录</button>
    </aside>
    <main class="desk">
      <header>
        <div>
          <small>{{ shop.name }} / 工作台</small>
          <h1>{{ tab }}</h1>
        </div>
        <button v-if="tab === '车源管理'" class="primary" @click="newCar">
          ＋ 录入车源</button
        ><button v-else class="sub" :disabled="busy" @click="act(refresh)">
          刷新数据
        </button>
      </header>
      <p role="alert" class="error" v-if="error">{{ error }}</p>
      <template v-if="tab === '车源管理'"
        ><div class="metrics">
          <div>
            <small>在售车辆</small
            ><strong>{{
              cars.filter((c) => c.status === "published").length
            }}</strong>
          </div>
          <div>
            <small>库存车源</small><strong>{{ cars.length }}</strong>
          </div>
          <button @click="change('看车预约')">
            <small>待确认预约</small
            ><strong>{{
              bookings.filter((b) => b.status === "pending").length
            }}</strong>
          </button>
        </div>
        <section class="panel">
          <div class="toolbar">
            <h2>车辆清单</h2>
            <div class="actions">
              <input
                aria-label="搜索车型"
                placeholder="搜索品牌车型"
                v-model="query"
              /><select v-model="filter" aria-label="按状态筛选">
                <option value="all">全部状态</option>
                <option
                  v-for="s in ['published', 'draft', 'offline']"
                  :value="s"
                >
                  {{ labels[s] }}
                </option></select
              ><button class="sub" :disabled="busy" @click="act(refresh)">
                刷新
              </button>
            </div>
          </div>
          <div class="car" v-for="v in shown" :key="v.id">
            <img v-if="v.photos[0]" :src="v.photos[0]" :alt="v.model" />
            <div class="no-photo" v-else>暂无照片</div>
            <div class="car-info">
              <span class="tag" :data-state="v.status">{{
                labels[v.status]
              }}</span>
              <h3>{{ v.model }}</h3>
              <small
                >{{ v.registered }} 上牌 ·
                {{ v.km.toLocaleString() }} 公里</small
              >
            </div>
            <strong class="price"
              >{{ money(v.price) }}<small> 万元</small></strong
            ><button class="sub" @click="editor = v">编辑</button>
          </div>
          <p v-if="!shown.length" class="empty">暂无符合条件的车源</p>
        </section></template
      >
      <section class="panel" v-if="tab === '看车预约'">
        <div v-for="b in bookings" :key="b.id" class="booking">
          <div class="row">
            <h3>{{ b.model }}</h3>
            <span class="tag" :data-state="b.status">{{
              labels[b.status]
            }}</span>
          </div>
          <div>{{ b.contact }} · {{ b.phone }}</div>
          <p>到店时间　{{ dateTime(b.arrival) }}</p>
          <small>预约编号　{{ b.id }}</small>
          <div class="actions">
            <button
              v-if="b.status === 'pending'"
              :disabled="busy"
              class="primary"
              @click="move(b.id, 'confirmed')"
            >
              确认预约</button
            ><button
              v-if="b.status === 'confirmed'"
              :disabled="busy"
              class="primary"
              @click="move(b.id, 'arrived')"
            >
              登记到店</button
            ><button
              v-if="['pending', 'confirmed'].includes(b.status)"
              class="sub"
              :disabled="busy"
              @click="move(b.id, 'cancelled')"
            >
              取消预约
            </button>
          </div>
        </div>
        <p v-if="!bookings.length" class="empty">本店还没有看车预约</p>
      </section>
      <section v-if="tab === '店铺设置'" class="settings">
        <article class="panel">
          <h2>{{ shop.name }}</h2>
          <p>{{ shop.address }}</p>
          <p>{{ shop.phone }}</p>
          <button
            v-if="wechat"
            class="primary"
            @click="showQR"
            :disabled="busy"
          >
            展示微信店铺码
          </button>
          <p v-else class="muted">
            开发者工具进店参数　<code>shop={{ shop.slug }}</code>
          </p>
          <img v-if="qr" class="qr" :src="qr" alt="微信店铺码" />
        </article>
        <article class="panel">
          <h2>员工绑定</h2>
          <p>员工在小程序「我的」输入绑定码后，即可管理本店车源和预约。</p>
          <button class="primary" :disabled="busy" @click="invite">
            生成一次性绑定码</button
          ><output v-if="code">{{ code }}</output
          ><small v-if="code">10 分钟内有效，使用一次后失效</small>
        </article>
      </section>
    </main>
    <VehicleEditor
      v-if="editor"
      :vehicle="editor"
      :base="base"
      @close="editor = undefined"
      @saved="
        editor = undefined;
        act(refresh);
      "
    />
  </div>
</template>
