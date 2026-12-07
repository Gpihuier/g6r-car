<script setup>
import { ref } from "vue";
import { onLoad, onShow, onShareAppMessage } from "@dcloudio/uni-app";
import {
  api,
  go,
  path,
  photo,
  price,
  prefix,
  login,
  task,
  signedIn,
  timeText,
} from "../../client";
const slug = ref(""),
  id = ref(""),
  v = ref(null),
  shop = ref(null),
  form = ref(false),
  canPhone = ref(false);
const name = ref(""),
  phone = ref(""),
  date = ref(""),
  time = ref(""),
  receipt = ref("");
const today = timeText(new Date()).slice(0, 10);
let previous = "",
  key = "";
const { run, busy, error } = task();
onLoad((q) => {
  slug.value = q.shop;
  id.value = q.id;
});
async function load() {
  const base = prefix(slug.value);
  [v.value, shop.value] = await Promise.all([
    api(base + "vehicles/" + id.value),
    api("/shops/" + encodeURIComponent(slug.value)),
  ]);
  uni.setStorageSync("lastShop", slug.value);
}
onShow(() => run(load));
onShareAppMessage(() => ({
  title: v.value?.model || "车辆详情",
  path: path("vehicle", slug.value, id.value),
  imageUrl: photo(v.value?.photos?.[0]),
}));
async function start() {
  // 详情支持游客浏览。点预约时才检查登录，手机号另由表单上的授权按钮获取，也可手填。
  if (!(await login())) return;
  const me = await api("/me");
  canPhone.value = !me.demo;
  form.value = true;
}
async function authorized(e) {
  if (!e.detail?.code) {
    error.value = "可手动填写联系电话";
    return;
  }
  await run(async () => {
    phone.value = (await api("/phone", "POST", { code: e.detail.code })).phone;
  });
}
async function submit() {
  if (!signedIn()) {
    if (!(await login())) return;
  }
  if (!name.value.trim() || !phone.value.trim() || !date.value || !time.value)
    throw Error("请填写联系人、电话和到店时间");
  const arrival = new Date(date.value + "T" + time.value + ":00+08:00");
  if (!(arrival > Date.now())) throw Error("请选择未来的到店时间");
  const input = {
    vehicle: Number(id.value),
    contact: name.value.trim(),
    phone: phone.value.trim(),
    arrival: arrival.toISOString(),
  };
  // 网络错误时保留同一提交标识，后端据此返回原预约。修改表单后才视作新请求。
  const fingerprint = JSON.stringify(input);
  if (previous !== fingerprint) {
    previous = fingerprint;
    key =
      Date.now().toString(36) +
      "-" +
      Math.random().toString(36).slice(2) +
      "-" +
      Math.random().toString(36).slice(2);
  }
  const res = await api(prefix(slug.value) + "bookings", "POST", {
    ...input,
    key,
  });
  receipt.value = res.id;
  form.value = false;
  previous = "";
}
</script>
<template>
  <view class="page"
    ><view v-if="v"
      ><swiper
        v-if="v.photos.length"
        class="hero"
        :indicator-dots="v.photos.length > 1"
        ><swiper-item v-for="p in v.photos" :key="p"
          ><image class="hero" mode="aspectFill" :src="photo(p)" /></swiper-item
      ></swiper>
      <view class="card"
        ><view class="row"
          ><text class="title">{{ v.model }}</text
          ><text class="badge">{{
            v.status === "published" ? "在售" : "已下架"
          }}</text></view
        ><text class="price">{{ price(v.price) }}</text
        ><text class="small">{{ v.registered }} 首次上牌 · {{ v.km }} 公里</text
        ><view class="line">车况说明</view><text>{{ v.notes }}</text></view
      >
      <view v-if="shop" class="card"
        ><text class="title">{{ shop.name }}</text
        ><text class="small">{{ shop.address }} · {{ shop.phone }}</text
        ><view class="actions"
          ><button class="light" @click="go('shop', slug)">全部车源</button
          ><button class="light" open-type="share">分享给好友</button></view
        ></view
      >
      <view v-if="receipt" class="card"
        ><text class="title">预约已提交</text
        ><text class="small">预约编号 {{ receipt }}</text
        ><button class="btn" @click="go('bookings', slug)">
          查看我的预约
        </button></view
      >
      <view v-else-if="v.status === 'published'"
        ><button v-if="!form" class="btn" :disabled="busy" @click="run(start)">
          {{ signedIn() ? "预约看车" : "微信登录并预约" }}
        </button>
        <view v-else class="card"
          ><text class="title">预约到店看车</text
          ><label class="field"
            >联系人<input v-model="name" maxlength="40" /></label
          ><label class="field"
            >联系电话<input
              v-model="phone"
              type="text"
              maxlength="24"
              placeholder="可手动填写"
          /></label>
          <button
            v-if="canPhone"
            open-type="getPhoneNumber"
            class="light"
            @getphonenumber="authorized"
          >
            使用微信手机号
          </button>
          <picker
            mode="date"
            :start="today"
            @change="date = $event.detail.value"
            ><view class="pick">{{ date || "选择到店日期" }}</view></picker
          ><picker mode="time" @change="time = $event.detail.value"
            ><view class="pick">{{
              time || "选择到店时间（北京时间）"
            }}</view></picker
          >
          <button class="btn space" :disabled="busy" @click="run(submit)">
            提交预约
          </button></view
        ></view
      >
      <view v-else class="empty">该车已下架，可查看本店其他车源。</view></view
    ><view v-if="error" class="warn">{{ error }}</view></view
  >
</template>
