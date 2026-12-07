<script setup>
import { ref } from "vue";
import { onLoad } from "@dcloudio/uni-app";
import { api, prefix, photo, upload, task, toast } from "../../client";
const slug = ref(""),
  id = ref(""),
  initial = ref("draft"),
  ready = ref(false);
const v = ref({
  model: "",
  registered: "",
  km: "",
  price: "",
  notes: "",
  photos: [],
  status: "draft",
});
const { run, busy, error } = task();
onLoad((q) => {
  slug.value = q.shop;
  id.value = q.id || "";
  run(async () => {
    if (id.value) {
      const list = await api(prefix(slug.value) + "manage/vehicles");
      const found = list.find((c) => String(c.id) === id.value);
      if (!found) throw Error("本店没有该车源");
      v.value = found;
      initial.value = found.status;
    }
    ready.value = true;
  });
});
async function choose() {
  const count = 9 - v.value.photos.length;
  if (!count) throw Error("最多 9 张照片");
  const files = await new Promise((resolve, reject) =>
    uni.chooseImage({
      count,
      sourceType: ["album", "camera"],
      sizeType: ["compressed"],
      success: (r) => resolve(r.tempFilePaths),
      fail: (e) =>
        e.errMsg.includes("cancel")
          ? resolve([])
          : reject(Error("无法打开相机或相册")),
    }),
  );
  // 按选图顺序保存上传后返回的路径。首张用作封面，点击保存或发布时再关联到车源。
  for (const f of files) v.value.photos.push(await upload(slug.value, f));
}
async function save(status) {
  if (
    !v.value.model.trim() ||
    !v.value.registered ||
    v.value.km === "" ||
    v.value.price === ""
  )
    throw Error("请填写车型、上牌年月、里程和售价");
  const data = {
    ...v.value,
    km: Number(v.value.km),
    price: Number(v.value.price),
    status,
  };
  await api(
    prefix(slug.value) + "manage/vehicles" + (id.value ? "/" + id.value : ""),
    id.value ? "PUT" : "POST",
    data,
  );
  toast("车源已保存");
  uni.navigateBack();
}
</script>
<template>
  <view class="page"
    ><view v-if="ready" class="card"
      ><text class="title">{{ id ? "编辑车源" : "录入车源" }}</text>
      <label class="field"
        >品牌车型<input
          v-model="v.model"
          maxlength="100"
          placeholder="例如 大众 高尔夫 1.4T"
      /></label>
      <picker
        mode="date"
        fields="month"
        @change="v.registered = $event.detail.value"
        ><view class="pick"
          >首次上牌　{{ v.registered || "选择年月" }}</view
        ></picker
      >
      <label class="field"
        >里程（公里）<input type="number" v-model="v.km" /></label
      ><label class="field"
        >售价（元）<input type="number" v-model="v.price" /></label
      ><label class="field"
        >车况说明<textarea maxlength="1200" v-model="v.notes" />
      </label>
      <view class="line">车辆照片 · {{ v.photos.length }} / 9</view
      ><view v-for="(p, i) in v.photos" :key="p + i" class="row line"
        ><image class="thumb" mode="aspectFill" :src="photo(p)" /><button
          class="light"
          :disabled="busy"
          @click="v.photos.splice(i, 1)"
        >
          移除
        </button></view
      >
      <button class="light space" :disabled="busy" @click="run(choose)">
        拍照或从相册选择</button
      ><view class="actions"
        ><button
          class="btn"
          :disabled="busy"
          @click="run(() => save('published'))"
        >
          {{ initial === "published" ? "保存修改" : "发布车源" }}</button
        ><button
          v-if="initial === 'draft'"
          class="light"
          :disabled="busy"
          @click="run(() => save('draft'))"
        >
          存草稿</button
        ><button
          v-else
          class="light"
          :disabled="busy"
          @click="run(() => save('offline'))"
        >
          {{ initial === "offline" ? "保存为下架" : "下架车辆" }}
        </button></view
      ></view
    ><view v-if="error" class="warn">{{ error }}</view></view
  >
</template>
