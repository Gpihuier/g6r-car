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
  labels,
  task,
} from "../../client";
const slug = ref(""),
  cars = ref([]),
  shop = ref(null);
const { run, error, busy } = task();
onLoad((q) => {
  slug.value = q.shop;
});
async function load() {
  [cars.value, shop.value] = await Promise.all([
    api(prefix(slug.value) + "manage/vehicles"),
    api("/shops/" + encodeURIComponent(slug.value)),
  ]);
}
onShow(() => run(load));
onShareAppMessage((e) => {
  const id = e.target?.dataset?.id;
  const v = cars.value.find((c) => String(c.id) === String(id));
  return v
    ? {
        title: v.model,
        path: path("vehicle", slug.value, v.id),
        imageUrl: photo(v.photos[0]),
      }
    : { title: shop.value?.name || "车行展厅", path: path("shop", slug.value) };
});
</script>
<template>
  <view class="page"
    ><view class="head"
      ><text class="name">{{ shop?.name || "商家工作台" }}</text
      ><view class="actions"
        ><button class="light" @click="go('edit', slug)">＋ 拍照发车</button
        ><button class="light" @click="go('bookings', slug, 'manage')">
          处理预约
        </button></view
      ></view
    ><view class="row space"
      ><text class="title">本店车源</text
      ><button class="light" :disabled="busy" @click="run(load)">
        刷新
      </button></view
    >
    <view v-for="v in cars" :key="v.id" class="card flush"
      ><image
        v-if="v.photos[0]"
        class="hero"
        mode="aspectFill"
        :src="photo(v.photos[0])"
      /><view class="pad"
        ><text class="badge">{{ labels[v.status] }}</text
        ><text class="title">{{ v.model }}</text
        ><text class="price">{{ price(v.price) }}</text
        ><view class="actions"
          ><button class="light" @click="go('edit', slug, v.id)">
            编辑车源</button
          ><button
            v-if="v.status === 'published'"
            class="btn"
            open-type="share"
            :data-id="v.id"
          >
            分享车源
          </button></view
        ></view
      ></view
    >
    <view v-if="!busy && !cars.length && !error" class="empty"
      >暂无车源，可以开始拍照发车。</view
    ><view v-if="error" class="warn">{{ error }}</view></view
  >
</template>
