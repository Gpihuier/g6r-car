<script setup lang="ts">
import { ref } from "vue";
import { api, request, type Vehicle } from "./api";
const props = defineProps<{ vehicle: Vehicle; base: string }>();
const emit = defineEmits<{ close: []; saved: [] }>();
const form = ref<Vehicle>({
  ...props.vehicle,
  photos: [...props.vehicle.photos],
});
const busy = ref(false),
  error = ref("");
async function upload(e: Event) {
  const input = e.target as HTMLInputElement;
  const files = Array.from(input.files || []);
  busy.value = true;
  error.value = "";
  try {
    if (files.length + form.value.photos.length > 9)
      throw Error("最多可上传 9 张照片");
    for (const file of files) {
      const data = new FormData();
      data.append("photo", file);
      const res = await request(props.base + "photos", {
        method: "POST",
        body: data,
      });
      form.value.photos.push((await res.json()).url);
    }
  } catch (e) {
    error.value = String((e as Error).message);
  } finally {
    busy.value = false;
    input.value = "";
  }
}
async function save() {
  busy.value = true;
  error.value = "";
  try {
    const v = form.value;
    await api(
      props.base + "vehicles" + (v.id ? "/" + v.id : ""),
      v.id ? "PUT" : "POST",
      v,
    );
    emit("saved");
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="veil">
    <section
      class="dialog"
      role="dialog"
      aria-modal="true"
      aria-labelledby="edit-title"
    >
      <div class="row">
        <h2 id="edit-title">{{ form.id ? "编辑车源" : "录入车源" }}</h2>
        <button class="sub" :disabled="busy" @click="emit('close')">
          关闭
        </button>
      </div>
      <form @submit.prevent="save">
        <label
          >品牌车型<input
            v-model.trim="form.model"
            required
            maxlength="100"
            placeholder="例如 大众 高尔夫 1.4T"
        /></label>
        <div class="grid2">
          <label
            >首次上牌<input
              type="month"
              required
              v-model="form.registered" /></label
          ><label
            >行驶里程（公里）<input
              type="number"
              min="0"
              max="3000000"
              required
              v-model.number="form.km"
          /></label>
          <label
            >售价（元）<input
              type="number"
              min="1"
              max="100000000"
              required
              v-model.number="form.price" /></label
          ><label
            >展示状态<select v-model="form.status">
              <option
                v-if="!vehicle.id || vehicle.status === 'draft'"
                value="draft"
              >
                草稿
              </option>
              <option value="published">在售</option>
              <option
                v-if="vehicle.id && vehicle.status !== 'draft'"
                value="offline"
              >
                已下架
              </option>
            </select></label
          >
        </div>
        <label
          >车况说明<textarea
            rows="3"
            maxlength="1200"
            v-model="form.notes"
          ></textarea>
        </label>
        <label
          >车辆照片 · {{ form.photos.length }} / 9<input
            type="file"
            accept="image/jpeg,image/png"
            multiple
            :disabled="busy"
            @change="upload"
        /></label>
        <div class="thumbs">
          <button
            v-for="(photo, i) in form.photos"
            :key="photo + i"
            type="button"
            title="移除照片"
            :disabled="busy"
            @click="form.photos.splice(i, 1)"
          >
            <img :src="photo" alt="车辆照片" /><b>×</b>
          </button>
        </div>
        <p class="error" v-if="error">{{ error }}</p>
        <button class="primary" :disabled="busy">
          {{ busy ? "处理中…" : "保存车源" }}
        </button>
      </form>
    </section>
  </div>
</template>
