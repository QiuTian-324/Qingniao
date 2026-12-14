<template>
  <section class="auth-brand">
    <div class="auth-brand__inner">
      <div class="auth-brand__logo">
        <span>IM</span>
      </div>
      <h1 class="auth-brand__title">IM&nbsp;Office</h1>
      <p class="auth-brand__slogan">让沟通回到工作本身</p>

      <ul class="auth-brand__points">
        <li>即时消息，通讯录自动同步</li>
        <li>好友申请，一键通过或拒绝</li>
        <li>桌面常驻，重要消息不遗漏</li>
      </ul>
    </div>

    <div class="auth-brand__deco auth-brand__deco--1" />
    <div class="auth-brand__deco auth-brand__deco--2" />
    <div class="auth-brand__deco auth-brand__deco--3" />

    <p class="auth-brand__footer">内部协作工具 · 请勿外传</p>
  </section>
</template>

<script setup lang="ts"></script>

<style scoped lang="scss">
.auth-brand {
  position: relative;
  flex: 1 1 50%;
  min-width: 0;
  overflow: hidden;
  padding: 56px 56px 32px;
  background:
    radial-gradient(circle at 82% 14%, rgba(255, 255, 255, 0.22), transparent 46%),
    linear-gradient(150deg, #245bdb 0%, #3370ff 52%, #4e83fd 100%);
  color: #fff;
  display: flex;
  flex-direction: column;
  justify-content: space-between;

  &__inner {
    position: relative;
    z-index: 2;
  }

  &__logo {
    width: 48px;
    height: 48px;
    border-radius: 14px;
    background: rgba(255, 255, 255, 0.16);
    border: 1px solid rgba(255, 255, 255, 0.3);
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 18px;
    letter-spacing: 1px;
    margin-bottom: 28px;
  }

  &__title {
    margin: 0;
    font-size: 32px;
    line-height: 1.2;
    font-weight: 600;
    letter-spacing: 0.5px;
  }

  &__slogan {
    margin: 12px 0 0;
    font-size: 15px;
    color: rgba(255, 255, 255, 0.82);
  }

  &__points {
    list-style: none;
    padding: 0;
    margin: 36px 0 0;
    display: flex;
    flex-direction: column;
    gap: 12px;

    li {
      position: relative;
      padding-left: 18px;
      font-size: 13px;
      color: rgba(255, 255, 255, 0.9);

      &::before {
        content: '';
        position: absolute;
        left: 0;
        top: 7px;
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background: rgba(255, 255, 255, 0.7);
      }
    }
  }

  &__deco {
    position: absolute;
    border-radius: 50%;
    border: 1px solid rgba(255, 255, 255, 0.18);
    z-index: 1;

    &--1 {
      width: 420px;
      height: 420px;
      right: -140px;
      bottom: -160px;
      background: rgba(255, 255, 255, 0.06);
    }

    &--2 {
      width: 220px;
      height: 220px;
      right: 40px;
      bottom: -20px;
      background: rgba(255, 255, 255, 0.05);
    }

    &--3 {
      width: 120px;
      height: 120px;
      left: -40px;
      bottom: 90px;
      background: rgba(255, 255, 255, 0.04);
    }
  }

  &__footer {
    position: relative;
    z-index: 2;
    margin: 0;
    font-size: 12px;
    color: rgba(255, 255, 255, 0.55);
  }
}

@media (max-width: 960px) {
  .auth-brand {
    display: none;
  }
}
</style>
