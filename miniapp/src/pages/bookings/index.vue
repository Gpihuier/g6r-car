<script setup>
import { ref } from "vue";
import { onLoad, onShow } from "@dcloudio/uni-app";
import { api, labels, prefix, timeText, task } from "../../client";
const slug = ref(""),
  manage = ref(false),
  rows = ref([]);
const { run, busy, error } = task();
onLoad((q) => {
  slug.value = q.shop;
  manage.value = q.id === "manage";
});
const base = () =>
  prefix(slug.value) + (manage.value ? "manage/" : "") + "bookings";
async function load() {
  rows.value = await api(base());
}
onShow(() => run(load));
async function move(id, status) {
  await api(base() + "/" + id, "PATCH", { status });
  await load();
}
</script>
<template>
  <view class="page"
    ><view class="head row"
      ><text class="name">{{ manage ? "本店预约" : "我的预约" }}</text
      ><button class="light" :disabled="busy" @click="run(load)">
        刷新
      </button></view
    ><view v-if="error" class="warn">{{ error }}</view
    ><view v-for="b in rows" :key="b.id" class="card"
      ><text class="badge">{{ labels[b.status] }}</text
      ><text class="title">{{ b.model }}</text
      ><view class="line">到店时间　{{ timeText(b.arrival) }}</view
      ><text class="small">{{ b.contact }} · {{ b.phone }}</text
      ><text class="small">{{ b.address }}</text
      ><text class="small" selectable>预约编号 {{ b.id }}</text
      ><view v-if="manage" class="actions"
        ><button
          v-if="b.status === 'pending'"
          class="btn"
          :disabled="busy"
          @click="run(() => move(b.id, 'confirmed'))"
        >
          确认预约</button
        ><button
          v-if="b.status === 'confirmed'"
          class="btn"
          :disabled="busy"
          @click="run(() => move(b.id, 'arrived'))"
        >
          登记到店</button
        ><button
          v-if="['pending', 'confirmed'].includes(b.status)"
          class="light"
          :disabled="busy"
          @click="run(() => move(b.id, 'cancelled'))"
        >
          取消预约
        </button></view
      ></view
    ><view v-if="!rows.length && !busy && !error" class="empty"
      >本店暂无预约记录</view
    ></view
  >
</template>
