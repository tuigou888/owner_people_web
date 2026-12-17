<script setup lang="ts">
const props = defineProps<{ slug: string }>()
const api = useApi()
// 站点设置：comments_enabled 为 "0" 时隐藏评论表单并拒绝新评论
const { commentsEnabled } = useSiteSettings()

// 不 await：SSR 期间自动填充，客户端导航时异步补齐
const { data: resp } = useAsyncData(
  `comments-${props.slug}`,
  () => api<{ data: any[] }>(`/api/v1/posts/${props.slug}/comments`),
)
const comments = computed(() => resp.value?.data ?? [])

// 平铺转两级树：parent_id 为 0 是根；回复的回复挂到根上，只展示两层
const tree = computed(() => {
  const list = comments.value.map((c: any) => ({ ...c, children: [] as any[] }))
  const map = new Map<number, any>()
  list.forEach((c: any) => map.set(c.id, c))
  const roots: any[] = []
  list.forEach((c: any) => {
    const parent = c.parent_id ? map.get(c.parent_id) : undefined
    if (!parent) {
      roots.push(c)
      return
    }
    const root = parent.parent_id ? map.get(parent.parent_id) || parent : parent
    root.children.push(c)
  })
  return roots
})

const form = reactive({
  author_name: '',
  author_email: '',
  content: '',
  website: '', // 蜜罐字段：正常用户不可见，机器人填了会被服务端丢弃
  parent_id: 0,
})
const replyTo = ref<{ id: number; name: string } | null>(null)
const sending = ref(false)
const done = ref(false)
const errMsg = ref('')

const fmt = (iso: string) =>
  iso ? new Date(iso).toLocaleString('zh-CN', { hour12: false }) : ''

function reply(c: any) {
  replyTo.value = { id: c.id, name: c.author_name }
  form.parent_id = c.id
}

function cancelReply() {
  replyTo.value = null
  form.parent_id = 0
}

async function submit() {
  errMsg.value = ''
  done.value = false
  if (!form.author_name.trim() || !form.content.trim()) {
    errMsg.value = '昵称和内容必填'
    return
  }
  sending.value = true
  try {
    await api(`/api/v1/posts/${props.slug}/comments`, { method: 'POST', body: { ...form } })
    done.value = true
    form.content = ''
    cancelReply()
  } catch (e: any) {
    errMsg.value = e?.data?.error || '提交失败，请稍后再试'
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <section class="comments">
    <h2>评论（{{ comments.length }}）</h2>

    <p v-if="!comments.length" class="empty-c">还没有评论，来抢沙发。</p>

    <div v-for="c in tree" :key="c.id" class="comment">
      <p class="head">
        <span class="name">{{ c.author_name }}</span>
        <span class="time">{{ fmt(c.created_at) }}</span>
        <span class="reply-btn" @click="reply(c)">回复</span>
      </p>
      <p class="content">{{ c.content }}</p>

      <div v-for="cc in c.children" :key="cc.id" class="comment child">
        <p class="head">
          <span class="name">{{ cc.author_name }}</span>
          <span class="time">{{ fmt(cc.created_at) }}</span>
        </p>
        <p class="content">{{ cc.content }}</p>
      </div>
    </div>

    <form v-if="commentsEnabled" class="comment-form" @submit.prevent="submit">
      <p v-if="replyTo" class="replying">
        回复 @{{ replyTo.name }}
        <span class="reply-btn" @click="cancelReply">（取消）</span>
      </p>
      <input v-model="form.author_name" placeholder="昵称（必填）" maxlength="32" />
      <input v-model="form.author_email" placeholder="邮箱（可选，不公开）" type="email" />
      <!-- 蜜罐：正常用户看不见，机器人填了会被服务端丢弃 -->
      <input v-model="form.website" class="hp" tabindex="-1" autocomplete="off" aria-hidden="true" />
      <textarea v-model="form.content" placeholder="说点什么…（1000 字以内）" maxlength="1000" />
      <p v-if="errMsg" class="comment-err">{{ errMsg }}</p>
      <p v-if="done" class="comment-ok">已提交，审核通过后展示。</p>
      <button :disabled="sending">{{ sending ? '提交中…' : '发表评论' }}</button>
    </form>
    <p v-else class="comment-off">评论已关闭</p>
  </section>
</template>
