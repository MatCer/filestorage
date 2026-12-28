<template>
  <button v-if="canCreate" type="button" class="new-button" aria-haspopup="menu" @click="openMenu">
    <i class="material-symbols" aria-hidden="true">add</i>
    {{ t("general.new", { suffix: "" }) }}
  </button>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations, state } from "@/store/index.ts";

const { t } = useI18n();

const canCreate = computed(() =>
  getters.isShare()
    ? state.shareInfo?.shareType !== "upload" && !!state.shareInfo?.allowCreate
    : !!getters.sourcePermissions().create,
);

function openMenu(event: MouseEvent) {
  const button = (event.currentTarget as HTMLElement).getBoundingClientRect();
  mutations.resetSelected();
  mutations.showPrompt({
    name: "ContextMenu",
    props: { createOnly: true, posX: button.left, posY: button.bottom + 4 },
  });
}
</script>

<style scoped>
.new-button {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  flex: none;
  height: 2.25rem;
  padding: 0 1rem 0 0.6rem;
  border: 0;
  border-radius: 999px;
  background: var(--primaryColor);
  color: white;
  font: inherit;
  font-weight: 500;
  cursor: pointer;
}

.new-button:hover {
  background: color-mix(in srgb, var(--primaryColor) 85%, black);
}

.new-button:focus-visible {
  outline: 2px solid var(--primaryColor);
  outline-offset: 2px;
}
</style>
