<template>
  <div class="im-avatar" :style="wrapperStyle">
    <img
      v-if="showImage"
      class="im-avatar__img"
      :src="avatar"
      :alt="name"
      @error="onError"
    />
    <span v-else class="im-avatar__text">{{ text }}</span>
    <span v-if="online === true" class="im-avatar__dot" :style="dotStyle" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { avatarColor, avatarText, isImageAvatar } from '@/utils/avatar'

const props = withDefaults(
  defineProps<{
    avatar?: string
    name?: string
    size?: number
    online?: boolean
    square?: boolean
  }>(),
  {
    avatar: '',
    name: '',
    size: 40,
    online: undefined,
    square: false
  }
)

const imgError = ref(false)

watch(
  () => props.avatar,
  () => {
    imgError.value = false
  }
)

const showImage = computed(() => isImageAvatar(props.avatar) && !imgError.value)
const text = computed(() => avatarText(props.name))
const color = computed(() => avatarColor(props.name || 'anonymous'))

const wrapperStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  borderRadius: props.square ? `${Math.round(props.size * 0.2)}px` : `${Math.round(props.size * 0.32)}px`,
  background: showImage.value ? 'transparent' : color.value,
  fontSize: `${Math.round(props.size * 0.42)}px`
}))

const dotStyle = computed(() => ({
  width: `${Math.max(8, Math.round(props.size * 0.24))}px`,
  height: `${Math.max(8, Math.round(props.size * 0.24))}px`
}))

function onError() {
  imgError.value = true
}
</script>

<style scoped lang="scss">
.im-avatar {
  position: relative;
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: visible;
  color: #fff;
  font-weight: 500;
  letter-spacing: 0.5px;

  &__img {
    width: 100%;
    height: 100%;
    border-radius: inherit;
    object-fit: cover;
    display: block;
  }

  &__text {
    line-height: 1;
    transform: translateY(-0.5px);
  }

  &__dot {
    position: absolute;
    right: -1px;
    bottom: -1px;
    border-radius: 50%;
    background: var(--im-success);
    border: 2px solid #fff;
    box-sizing: content-box;
  }
}
</style>
