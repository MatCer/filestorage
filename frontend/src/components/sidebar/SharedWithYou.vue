<template>
  <section v-if="shares.length" class="shared-with-you" :aria-label="t('sidebar.sharedWithYou')">
    <h3>{{ t("sidebar.sharedWithYou") }}</h3>
    <router-link
      v-for="share in shares"
      :key="share.hash"
      :to="`/public/share/${encodeURIComponent(share.hash)}/`"
      class="action button sidebar-link-button"
      :title="t('sidebar.sharedBy', { owner: share.owner })"
    >
      <i class="material-symbols link-icon" aria-hidden="true">group</i>
      <span class="shared-name">{{ share.name }}</span>
      <span class="shared-owner">{{ share.owner }}</span>
    </router-link>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { shareApi } from "@/api/index.js";
import { useI18n } from "@/i18n/index.ts";

const { t } = useI18n();
const shares = ref<{ hash: string; name: string; owner: string; shareType: string }[]>([]);

onMounted(async () => {
  shares.value = await shareApi.received();
});
</script>

<style scoped>
.shared-with-you {
  padding-top: 0.75rem;
}

h3 {
  margin: 0;
  padding: 0.25rem 0.75rem 0;
  font-size: 0.8rem;
  font-weight: 500;
  opacity: 0.7;
}

a {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin: 0;
}

.shared-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: start;
}

.shared-owner {
  font-size: 0.8rem;
  opacity: 0.7;
}
</style>
