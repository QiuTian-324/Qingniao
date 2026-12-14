<template>
  <div class="im-empty">
    <svg class="im-empty__art" viewBox="0 0 120 120" fill="none" xmlns="http://www.w3.org/2000/svg">
      <rect x="14" y="30" width="76" height="54" rx="14" fill="#EDF2FF" />
      <rect x="30" y="44" width="88" height="58" rx="16" fill="#DCE7FF" />
      <rect x="44" y="60" width="34" height="5" rx="2.5" fill="#A9C1FF" />
      <rect x="44" y="72" width="52" height="5" rx="2.5" fill="#C3D4FF" />
      <circle cx="96" cy="34" r="13" fill="#3370FF" opacity="0.14" />
      <circle cx="96" cy="34" r="5" fill="#3370FF" opacity="0.5" />
    </svg>
    <p class="im-empty__title">{{ title }}</p>
    <p v-if="description" class="im-empty__desc">{{ description }}</p>
    <div v-if="$slots.default" class="im-empty__action">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    title?: string
    description?: string
  }>(),
  {
    title: '暂无内容',
    description: ''
  }
)
</script>

<style scoped lang="scss">
.im-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 24px;
  text-align: center;

  &__art {
    width: 120px;
    height: 120px;
    margin-bottom: 12px;
  }

  &__title {
    margin: 0;
    font-size: 14px;
    color: var(--im-text-2);
  }

  &__desc {
    margin: 6px 0 0;
    font-size: 13px;
    color: var(--im-text-3);
    max-width: 320px;
    line-height: 1.6;
  }

  &__action {
    margin-top: 16px;
  }
}
</style>
