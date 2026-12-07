<script setup>
import { ref } from "vue";
import { onLoad, onShow, onShareAppMessage } from "@dcloudio/uni-app";
import { api, go, path, photo, price, prefix, task } from "../../client";
const slug = ref(""),
  shop = ref(null),
  cars = ref([]),
  demo = ref(false);
const { run, error, busy } = task();
onLoad((q) => {
  // 扫店铺码读取 scene，打开店铺分享读取 shop；普通启动才回到上次访问的店铺。
  slug.value = q.scene
    ? decodeURIComponent(q.scene)
    : q.shop || uni.getStorageSync("lastShop") || "";
});
onShow(() => run(load));
async function load() {
  const cfg = await api("/settings");
  demo.value = cfg.demo;
  if (!slug.value) return;
  shop.value = await api("/shops/" + encodeURIComponent(slug.value));
  uni.setStorageSync("lastShop", slug.value);
  cars.value = await api(prefix(slug.value) + "vehicles");
}
function enter(s) {
  uni.reLaunch({ url: path("shop", s) });
}
onShareAppMessage(() => ({
  title: shop.value?.name || "车行展厅",
  path: path("shop", slug.value),
}));
</script>
<template>
  <view class="page"
    ><view v-if="shop" class="head"
      ><view class="row"
        ><text class="name">{{ shop.name }}</text
        ><button class="light" @click="go('account', slug)">我的</button></view
      ><text class="subtle">{{ shop.address }}</text
      ><text class="subtle">{{ shop.phone }}</text></view
    >
    <view v-if="error" class="warn"
      >{{ error }} <text @click="run(load)">重试</text></view
    ><view v-if="shop"
      ><view class="row space"
        ><text class="title">在售车源</text
        ><text class="small">{{ cars.length }} 辆</text></view
      >
      <view
        v-for="v in cars"
        :key="v.id"
        class="card flush"
        @click="go('vehicle', slug, v.id)"
        ><image
          v-if="v.photos[0]"
          class="hero"
          mode="aspectFill"
          :src="photo(v.photos[0])"
        /><view class="pad"
          ><text class="title">{{ v.model }}</text
          ><text class="small">{{ v.registered }} 上牌 · {{ v.km }} 公里</text
          ><text class="price">{{ price(v.price) }}</text></view
        ></view
      ><view v-if="!cars.length && !busy" class="empty"
        >暂无在售车辆</view
      ></view
    >
    <view v-if="!shop && !busy && !error" class="card"
      ><text class="title">进入车行展厅</text
      ><text class="small"
        >扫描车行的小程序码，或从好友分享的车辆卡片进入。</text
      ></view
    >
    <view v-if="demo" class="actions"
      ><text class="small">本地演示店铺</text
      ><button class="light" @click="enter('qinghe')">青禾车行</button
      ><button class="light" @click="enter('yuanshan')">远山车行</button></view
    ></view
  >
</template>
