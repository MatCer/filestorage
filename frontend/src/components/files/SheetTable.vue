<template>
  <div class="sheet">
    <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: a scrollable region needs focus for keyboard scrolling -->
    <div v-if="active" class="sheet-scroll" tabindex="0" role="region" :aria-label="active.name">
      <table>
        <thead>
          <tr>
            <th scope="col"></th>
            <th v-for="column in active.columns" :key="column" scope="col">{{ column }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, index) in active.rows" :key="index">
            <th scope="row">{{ index + 1 }}</th>
            <td v-for="(cell, column) in row" :key="column" :class="{ number: isNumeric(cell) }">{{ cell }}</td>
          </tr>
        </tbody>
      </table>
      <p v-if="active.truncated" class="sheet-note">{{ t("files.sheetTruncated") }}</p>
    </div>
    <div v-if="sheets.length > 1" class="sheet-tabs">
      <button
        v-for="(sheet, index) in sheets"
        :key="sheet.name"
        type="button"
        :aria-pressed="index === activeIndex"
        @click="activeIndex = index"
      >{{ sheet.name }}</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import type { Sheet } from "@/utils/spreadsheet.ts";

const props = defineProps<{ sheets: Sheet[] }>();

const { t } = useI18n();
const activeIndex = ref(0);
const active = computed(() => props.sheets[activeIndex.value]);

watch(() => props.sheets, () => { activeIndex.value = 0; });

function isNumeric(cell: string) {
  return /^[-(]?[\d\s.,]+[)%]?$/.test(cell);
}
</script>

<style scoped>
.sheet {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--background);
  color: var(--textPrimary);
  border: 1px solid var(--divider);
  border-radius: var(--borderRadius);
  overflow: hidden;
}

.sheet-scroll {
  flex: 1;
  overflow: auto;
}

.sheet-scroll:focus-visible,
.sheet-tabs button:focus-visible {
  outline: 2px solid var(--primaryColor);
  outline-offset: -2px;
}

table {
  border-collapse: separate;
  border-spacing: 0;
  font-size: 0.875rem;
  font-variant-numeric: tabular-nums;
}

th,
td {
  border: solid var(--divider);
  border-width: 0 1px 1px 0;
  padding: 0.3rem 0.6rem;
  height: 1.8rem;
  text-align: left;
  white-space: pre;
  max-width: 28rem;
  overflow: hidden;
  text-overflow: ellipsis;
}

td.number {
  text-align: right;
}

th {
  background: var(--surfaceSecondary);
  font-weight: 500;
  text-align: center;
  min-width: 2.75rem;
}

thead th {
  position: sticky;
  top: 0;
  z-index: 1;
}

tbody th {
  position: sticky;
  left: 0;
}

thead th:first-child {
  left: 0;
  z-index: 2;
}

.sheet-note {
  padding: 0.75rem 1rem;
}

.sheet-tabs {
  display: flex;
  gap: 0.25rem;
  padding: 0.35rem 0.5rem;
  overflow-x: auto;
  background: var(--surfaceSecondary);
  border-top: 1px solid var(--divider);
}

.sheet-tabs button {
  border: 0;
  border-radius: 0.4rem;
  padding: 0.4rem 0.9rem;
  background: transparent;
  color: inherit;
  font: inherit;
  white-space: nowrap;
  cursor: pointer;
}

.sheet-tabs button[aria-pressed="true"] {
  background: var(--background);
  font-weight: 500;
}
</style>
