<script setup lang="ts">
import {
  ArticleOutlined,
  FlagOutlined,
  LocalOfferOutlined,
  CommentOutlined,
  DashboardOutlined,
} from '@vicons/material';
import {
  AdminSiteSwitcher,
  WebKitApp,
  WebKitLayout,
  XPage,
  type WebKitMenuOption,
  useWebKit,
} from '@novelia/web-kit';
import { RouterView, useRoute } from 'vue-router';

const route = useRoute();

const { whoami } = useWebKit();

const menuOptions: WebKitMenuOption[] = [
  {
    label: '概览',
    key: 'overview',
    to: { name: 'overview' },
    icon: DashboardOutlined,
  },
  {
    label: '标签管理',
    key: 'categories',
    to: { name: 'categories' },
    icon: LocalOfferOutlined,
  },
  {
    label: '帖子管理',
    key: 'posts',
    to: { name: 'posts' },
    icon: ArticleOutlined,
  },
  {
    label: '评论管理',
    key: 'comments',
    to: { name: 'comments' },
    icon: CommentOutlined,
  },
  {
    label: '举报处理',
    key: 'reports',
    to: { name: 'reports' },
    icon: FlagOutlined,
  },
  {
    type: 'divider',
    key: 'theme-divider',
  },
];
</script>

<template>
  <WebKitApp>
    <WebKitLayout
      :navigation-options="menuOptions"
      :account-options="[]"
      :selected-navigation-key="String(route.name ?? '')"
    >
      <template #header-actions>
        <AdminSiteSwitcher current="forum" />
      </template>
      <RouterView v-if="whoami.isAdmin" />
      <XPage v-else>
        <section v-if="whoami.isSignedIn" class="py-12 text-center">
          <p class="text-4xl font-semibold text-muted">403</p>
          <h1 class="mt-4 text-xl font-medium text-default">需要管理员权限</h1>
          <p class="mt-2 text-muted">当前账号没有访问管理后台的权限。</p>
        </section>
        <p v-else class="py-12 text-center text-muted">
          请先通过右上角登录账号，再访问管理后台。
        </p>
      </XPage>
    </WebKitLayout>
  </WebKitApp>
</template>
