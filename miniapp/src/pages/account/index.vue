<script setup>
import { ref } from "vue";
import { onLoad, onShow } from "@dcloudio/uni-app";
import { api, go, login, logout, signedIn, task, toast } from "../../client";
const slug = ref(""),
  me = ref(null),
  code = ref("");
const { run, busy, error } = task();
onLoad((q) => {
  slug.value = q.shop;
});
async function refresh() {
  me.value = signedIn() ? await api("/me") : null;
}
onShow(() => run(refresh));
async function sign() {
  if (await login()) await refresh();
}
async function bind() {
  if (!code.value.trim()) throw Error("请输入电脑后台生成的绑定码");
  const res = await api("/bind", "POST", { code: code.value.trim() });
  code.value = "";
  await refresh();
  toast("已绑定车行");
  // 绑定码可能属于另一家车行，进入服务端确认绑定的店铺工作台。
  go("work", res.shop);
}
async function leave() {
  try {
    await logout();
  } finally {
    me.value = null;
  }
}
</script>
<template>
  <view class="page"
    ><view class="head"
      ><text class="name">我的</text
      ><text class="subtle">{{
        me ? (me.demo ? "本地演示账号" : "已使用微信登录") : "登录后可查看预约"
      }}</text></view
    ><view v-if="!me" class="card"
      ><button class="btn" :disabled="busy" @click="run(sign)">
        微信登录
      </button></view
    ><view v-else>
      <view class="card"
        ><text class="title">看车预约</text
        ><button class="light" @click="go('bookings', slug)">
          我的预约
        </button></view
      >
      <view class="card"
        ><text class="title">商家工作台</text
        ><button
          v-for="s in me.shops"
          class="btn space"
          :key="s.slug"
          @click="go('work', s.slug)"
        >
          管理{{ s.name }}</button
        ><label class="field"
          >绑定车行<input
            v-model="code"
            maxlength="12"
            placeholder="输入电脑后台生成的绑定码" /></label
        ><button class="light" :disabled="busy" @click="run(bind)">
          绑定并进入工作台
        </button></view
      >
      <button class="light" :disabled="busy" @click="run(leave)">
        退出登录
      </button></view
    ><view v-if="error" class="warn">{{ error }}</view></view
  >
</template>
