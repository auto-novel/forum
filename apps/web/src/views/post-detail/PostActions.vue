<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui';
import {
  ChatBubbleOutlineOutlined,
  EditOutlined,
  MoreVertOutlined,
  ShareOutlined,
} from '@vicons/material';
import { computed, nextTick, onScopeDispose, ref, watch } from 'vue';
import {
  ReportDialog,
  Toast,
  UserBlacklistDialog,
  UserModerationDialog,
  XConfirmDialog,
  copyToClipboard,
  getApiErrorMessage,
  useWebKit,
} from '@novelia/web-kit';

import { useForumApi, type Post } from '@/api';
import { useCommentStore } from '@/stores/comment';
import { usePostStore } from '@/stores/post';
import PostFavoriteButton from './PostFavoriteButton.vue';
import PostShareDialog from './PostShareDialog.vue';

const props = defineProps<{
  post: Post;
  canFavorite: boolean;
  favoriteLoading: boolean;
}>();

const emit = defineEmits<{
  favorite: [];
  comments: [];
  edit: [];
  deleted: [];
  updated: [patch: Partial<Pick<Post, 'pinOrder' | 'commentsLocked'>>];
  authorCommentsDeleted: [];
}>();

const forumApi = useForumApi();
const { whoami } = useWebKit();
const postStore = usePostStore();
const commentStore = useCommentStore();
const blacklistOpen = ref(false);
const reportOpen = ref(false);
const menuTrigger = ref<{ $el: HTMLElement }>();
const canBlockAuthor = computed(
  () => whoami.value.isSignedIn && !isOwner.value,
);
const actionLoading = ref(false);
const copying = ref(false);
const shareOpen = ref(false);
const shareTrigger = ref<{ $el: HTMLElement }>();
const confirmationAction = ref<'delete' | 'hide'>();
const userModerationAction = ref<'strike' | 'ban'>();
let context = 0;
watch(
  () => [props.post.id, whoami.value.user?.id],
  (next, previous) => {
    if (next.some((value, index) => value !== previous[index])) {
      context++;
      actionLoading.value = false;
      shareOpen.value = false;
      blacklistOpen.value = false;
      reportOpen.value = false;
      confirmationAction.value = undefined;
      userModerationAction.value = undefined;
    }
  },
  { flush: 'sync' },
);
onScopeDispose(() => context++);
const asAdmin = computed(() => whoami.value.asAdmin);
const isOwner = computed(() => whoami.value.user?.id === props.post.authorId);
const canManagePost = computed(() => isOwner.value || asAdmin.value);
const canDelete = computed(
  () =>
    asAdmin.value ||
    (isOwner.value &&
      Date.now() <= new Date(props.post.createdAt).getTime() + 20 * 60_000),
);
const canModerateAuthor = computed(() => asAdmin.value && !isOwner.value);
const moderationEvidence = computed(() =>
  [
    `论坛帖子 #${props.post.id}：${props.post.title}`,
    new URL(`/p/${props.post.id}`, window.location.origin).toString(),
  ].join('\n'),
);
const confirmation = computed(() =>
  confirmationAction.value === 'delete'
    ? {
        title: '删除帖子',
        description: '确定删除这篇帖子吗？',
        confirmLabel: '删除帖子',
      }
    : {
        title: '隐藏帖子',
        description: '确定隐藏这篇帖子吗？',
        confirmLabel: '隐藏帖子',
      },
);

async function copyPost() {
  if (copying.value) return;
  copying.value = true;
  // 失败文案已由 Toast 展示，这里只等待操作结束。
  await Toast.promise(copyToClipboard(props.post.content), {
    success: '帖子原文已复制',
    error: (reason) =>
      getApiErrorMessage(reason, '复制失败，请手动选择帖子内容复制'),
  }).catch(() => {});
  copying.value = false;
}

/** 由共享黑名单弹窗调用，请求成功后同步帖子与评论缓存。 */
async function setUserBlocked(userId: number, blocked: boolean) {
  await forumApi.setUserBlocked(userId, blocked);
  postStore.refreshBlacklist(userId, blocked);
  commentStore.refreshBlacklist(userId, blocked);
}

/** 由共享处罚弹窗调用，删除评论后同步评论缓存。 */
async function deleteCommentsByAuthor(userId: number) {
  await forumApi.deleteCommentsByAuthor(userId);
  commentStore.registerDeletedCommentsByAuthor(userId);
}

function editPost() {
  emit('edit');
}

function removePost() {
  void updateModeration(
    () => forumApi.deletePost(props.post.id),
    { status: 1 },
    '帖子已删除',
    '删除帖子失败',
  );
}

async function updateModeration(
  request: () => Promise<unknown>,
  patch: Partial<Pick<Post, 'pinOrder' | 'commentsLocked' | 'status'>>,
  successMessage: string,
  failureMessage: string,
) {
  if (actionLoading.value || !canManagePost.value) return;
  const requestContext = context;
  const isCurrent = () => requestContext === context;
  actionLoading.value = true;
  try {
    // 保留手动提示，避免切换帖子、账号或离开页面后展示过期结果。
    await request();
    if (!isCurrent()) return;
    Toast.success(successMessage);
    if (patch.status != null && patch.status !== 0) emit('deleted');
    else emit('updated', patch);
  } catch (reason) {
    if (!isCurrent()) return;
    const message = await getApiErrorMessage(reason, failureMessage);
    if (isCurrent()) Toast.error(message);
  } finally {
    if (isCurrent()) actionLoading.value = false;
  }
}

function hidePost() {
  void updateModeration(
    () => forumApi.setPostStatus(props.post.id, 1),
    { status: 1 },
    '帖子已隐藏',
    '隐藏帖子失败',
  );
}

function confirmAction() {
  const action = confirmationAction.value;
  confirmationAction.value = undefined;
  if (action === 'delete') void removePost();
  else if (action === 'hide') hidePost();
}

function handleConfirmationOpenChange(open: boolean) {
  if (!open) confirmationAction.value = undefined;
}

function handleUserModerationOpenChange(open: boolean) {
  if (!open) userModerationAction.value = undefined;
}

function togglePin() {
  const pinOrder = props.post.pinOrder == null ? 0 : null;
  const request = () =>
    pinOrder == null
      ? forumApi.unpinPost(props.post.id)
      : forumApi.pinPost(props.post.id, pinOrder);
  void updateModeration(
    request,
    { pinOrder },
    pinOrder == null ? '已取消置顶' : '帖子已置顶',
    pinOrder == null ? '取消置顶失败' : '置顶帖子失败',
  );
}

function toggleLock() {
  const commentsLocked = !props.post.commentsLocked;
  const request = () =>
    commentsLocked
      ? forumApi.lockPost(props.post.id)
      : forumApi.unlockPost(props.post.id);
  void updateModeration(
    request,
    { commentsLocked },
    commentsLocked ? '评论区已锁定' : '评论区已开放',
    commentsLocked ? '锁定评论失败' : '开放评论失败',
  );
}

// 菜单项并不是受控弹窗的 DialogTrigger，显式保留关闭后的回焦目标。
function restoreMenuFocus(event?: Event) {
  if (!menuTrigger.value?.$el.isConnected) return;
  event?.preventDefault();
  menuTrigger.value.$el.focus({ preventScroll: true });
}

function handleMenuCloseAutoFocus(event: Event) {
  if (
    confirmationAction.value ||
    blacklistOpen.value ||
    reportOpen.value ||
    userModerationAction.value
  )
    event.preventDefault();
}

function closeBlacklist() {
  blacklistOpen.value = false;
  void nextTick(() => restoreMenuFocus());
}

function closeReport() {
  reportOpen.value = false;
  void nextTick(() => restoreMenuFocus());
}

/** 由共享举报弹窗调用，绑定帖子目标后发起举报请求。 */
function createReport(input: { reason: string; detail?: string }) {
  return forumApi.createReport({
    targetType: 0,
    targetId: props.post.id,
    ...input,
  });
}

const menuItems = computed<DropdownMenuItem[][]>(() => {
  const management: DropdownMenuItem[] = [];
  if (asAdmin.value) {
    management.push(
      {
        label: props.post.pinOrder == null ? '置顶帖子' : '取消置顶',
        disabled: actionLoading.value,
        onSelect: togglePin,
      },
      {
        label: props.post.commentsLocked ? '开放评论' : '锁定评论',
        disabled: actionLoading.value,
        onSelect: toggleLock,
      },
      {
        label: '隐藏帖子',
        disabled: actionLoading.value,
        onSelect: () => {
          confirmationAction.value = 'hide';
        },
      },
    );
  }

  if (canDelete.value)
    management.push({
      label: '删除帖子',
      color: 'error',
      disabled: actionLoading.value,
      onSelect: () => {
        confirmationAction.value = 'delete';
      },
    });
  const author: DropdownMenuItem[] = [];
  if (canBlockAuthor.value)
    author.push(
      {
        label: '举报帖子',
        disabled: actionLoading.value,
        onSelect: () => {
          reportOpen.value = true;
        },
      },
      {
        label: props.post.authorBlocked ? '取消屏蔽' : '屏蔽用户',
        color: props.post.authorBlocked ? undefined : 'error',
        disabled: actionLoading.value,
        onSelect: () => {
          blacklistOpen.value = true;
        },
      },
    );
  if (canModerateAuthor.value)
    author.push(
      {
        label: '处罚用户',
        color: 'error',
        disabled: actionLoading.value,
        onSelect: () => {
          userModerationAction.value = 'strike';
        },
      },
      {
        label: '封禁用户',
        color: 'error',
        disabled: actionLoading.value,
        onSelect: () => {
          userModerationAction.value = 'ban';
        },
      },
    );
  return [
    [{ label: '复制原文', disabled: copying.value, onSelect: copyPost }],
    ...(management.length ? [management] : []),
    ...(author.length ? [author] : []),
  ];
});
</script>

<template>
  <section class="relative" aria-label="帖子快捷操作">
    <div class="flex flex-wrap items-center gap-2">
      <PostFavoriteButton
        v-if="canFavorite"
        prominent
        :favorited="post.favorited"
        :loading="favoriteLoading"
        @toggle="emit('favorite')"
      />
      <UButton
        to="#comments"
        color="neutral"
        variant="outline"
        size="lg"
        aria-controls="comments"
        @click.prevent="emit('comments')"
      >
        <ChatBubbleOutlineOutlined class="size-4" aria-hidden="true" />
        评论
      </UButton>
      <UButton
        v-if="canManagePost"
        color="neutral"
        variant="outline"
        size="lg"
        :disabled="actionLoading"
        @click="editPost"
      >
        <EditOutlined class="size-4" aria-hidden="true" />
        编辑
      </UButton>
      <UButton
        ref="shareTrigger"
        color="neutral"
        variant="ghost"
        square
        size="lg"
        aria-label="分享帖子"
        title="分享帖子"
        aria-haspopup="dialog"
        :aria-expanded="shareOpen"
        @click="shareOpen = true"
      >
        <ShareOutlined class="size-5" aria-hidden="true" />
      </UButton>
      <span class="inline-flex" :inert="actionLoading">
        <UDropdownMenu
          :items="menuItems"
          :content="{
            align: 'end',
            onCloseAutoFocus: handleMenuCloseAutoFocus,
          }"
          :ui="{ content: 'w-40' }"
        >
          <UButton
            ref="menuTrigger"
            color="neutral"
            variant="ghost"
            square
            size="lg"
            aria-label="更多操作"
            title="更多操作"
          >
            <MoreVertOutlined class="size-5" aria-hidden="true" />
          </UButton>
        </UDropdownMenu>
      </span>
    </div>
    <PostShareDialog
      :open="shareOpen"
      :post="post"
      :return-focus="shareTrigger?.$el"
      @update:open="shareOpen = $event"
    />
    <XConfirmDialog
      :open="confirmationAction != null"
      :title="confirmation.title"
      :description="confirmation.description"
      :confirm-label="confirmation.confirmLabel"
      :loading="actionLoading"
      danger
      @update:open="handleConfirmationOpenChange"
      @after:leave="restoreMenuFocus()"
      @confirm="confirmAction"
    />
    <UserBlacklistDialog
      v-if="blacklistOpen && canBlockAuthor"
      :user-id="post.authorId"
      :username="post.authorUsername"
      :author-blocked="post.authorBlocked"
      :set-user-blocked="setUserBlocked"
      @close="closeBlacklist"
    />
    <ReportDialog
      v-if="reportOpen && canBlockAuthor"
      :target-label="`帖子 #${post.id}`"
      :author-id="post.authorId"
      :create-report="createReport"
      @close="closeReport"
    />
    <UserModerationDialog
      v-if="userModerationAction"
      open
      :action="userModerationAction"
      :content="{ onCloseAutoFocus: restoreMenuFocus }"
      :user-id="post.authorId"
      :username="post.authorUsername"
      :evidence="moderationEvidence"
      :delete-comments-by-author="deleteCommentsByAuthor"
      @update:open="handleUserModerationOpenChange"
      @comments-deleted="emit('authorCommentsDeleted')"
    />
  </section>
</template>
