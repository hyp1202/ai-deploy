import { createApp, onMounted, ref } from "vue";
import "./style.css";

createApp({
  setup() {
    const items = ref([]); const status = ref("正在连接 MySQL 和 Redis…");
    onMounted(async () => {
      const health = await fetch("/api/health").then(response => response.json());
      items.value = await fetch("/api/items").then(response => response.json());
      status.value = health.database === "UP" && health.cache === "UP" ? "数据库与缓存均正常" : "服务异常";
    });
    return { items, status };
  },
  template: `<main><p>AI-Deploy runnable demo</p><h1>Vue 3 + Spring Boot + MySQL + Redis</h1><strong>{{ status }}</strong><ul><li v-for="item in items" :key="item.id">{{ item.name }}</li></ul></main>`
}).mount("#app");

