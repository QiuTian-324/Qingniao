<template>
  <div class="ai-page">
    <!-- 左侧会话列表 -->
    <aside class="ai-side">
      <div class="ai-side__brand">
        <span class="ai-logo"><el-icon :size="16"><MagicStick /></el-icon></span>
        <span class="ai-side__name">青鸟 AI</span>
      </div>

      <button class="ai-new" type="button" @click="newChat">
        <el-icon :size="15"><Plus /></el-icon>
        <span>新对话</span>
      </button>

      <div class="ai-side__list">
        <div v-if="!convs.length" class="ai-side__empty">还没有历史对话</div>
        <div
          v-for="c in convs"
          :key="c.id"
          class="ai-conv"
          :class="{ 'is-active': c.id === activeId }"
          @click="openConversation(c.id)"
        >
          <el-icon class="ai-conv__icon" :size="15"><ChatLineRound /></el-icon>
          <span class="ai-conv__title">{{ c.title || '新对话' }}</span>
          <span class="ai-conv__ops" @click.stop>
            <el-tooltip content="重命名" placement="top" :show-after="400">
              <button type="button" class="ai-conv__op" @click="renameConversation(c)">
                <el-icon :size="13"><EditPen /></el-icon>
              </button>
            </el-tooltip>
            <el-tooltip content="删除" placement="top" :show-after="400">
              <button type="button" class="ai-conv__op ai-conv__op--danger" @click="removeConversation(c)">
                <el-icon :size="13"><Delete /></el-icon>
              </button>
            </el-tooltip>
          </span>
        </div>
      </div>

      <div class="ai-side__foot">
        <span class="ai-side__foot-dot" />
        <span>由智谱 BigModel 提供模型能力</span>
      </div>
    </aside>

    <!-- 主区域 -->
    <section class="ai-main">
      <header class="ai-header">
        <div class="ai-header__title">{{ activeTitle }}</div>
        <span class="ai-header__badge">AI 生成内容仅供参考</span>
      </header>

      <div ref="scrollEl" class="ai-body" @scroll="onScroll">
        <div v-if="loadingConv" class="ai-loading">
          <el-icon class="is-loading" :size="22"><Loading /></el-icon>
        </div>

        <!-- 空状态：欢迎页 -->
        <div v-else-if="!messages.length" class="ai-welcome">
          <div class="ai-welcome__logo"><el-icon :size="30"><MagicStick /></el-icon></div>
          <h1 class="ai-welcome__title">{{ isImageMode ? '想画点什么？' : '嗨，我是青鸟 AI' }}</h1>
          <p class="ai-welcome__sub">
            {{ isImageMode ? '描述画面、风格和氛围，我来把它画出来' : '可以帮你写作、翻译、编程、分析问题，也能陪你随便聊聊' }}
          </p>
          <div class="ai-welcome__cards">
            <button
              v-for="s in suggestions"
              :key="s.title"
              type="button"
              class="ai-suggest"
              @click="applySuggestion(s.prompt)"
            >
              <span class="ai-suggest__title">{{ s.title }}</span>
              <span class="ai-suggest__desc">{{ s.desc }}</span>
            </button>
          </div>
        </div>

        <!-- 消息流 -->
        <div v-else class="ai-thread">
          <div v-for="m in messages" :key="m.id" class="msg" :class="[`msg--${m.role}`]">
            <!-- 用户消息 -->
            <template v-if="m.role === 'user'">
              <div class="msg__user-col">
                <div v-if="m.images?.length" class="msg__user-images">
                  <el-image
                    v-for="img in m.images"
                    :key="img.hash"
                    :src="img.thumbUrl || img.url"
                    :preview-src-list="[img.url]"
                    :initial-index="0"
                    fit="cover"
                    class="msg__user-img"
                    preview-teleported
                    @load="onImageLoaded"
                  />
                </div>
                <div v-if="m.content" class="msg__bubble">{{ m.content }}</div>
              </div>
            </template>

            <!-- 助手消息 -->
            <template v-else>
              <div class="msg__avatar"><el-icon :size="16"><MagicStick /></el-icon></div>
              <div class="msg__main">
                <!-- 文生图结果 -->
                <template v-if="m.kind === 'image'">
                  <div v-if="m.pending" class="gen-pending">
                    <el-icon class="is-loading" :size="16"><Loading /></el-icon>
                    <span>正在绘制画面，请稍候…</span>
                  </div>
                  <div v-else-if="m.images?.length" class="gen-grid">
                    <el-image
                      v-for="img in m.images"
                      :key="img.hash"
                      :src="img.url"
                      :preview-src-list="m.images.map((x) => x.url)"
                      fit="cover"
                      class="gen-img"
                      preview-teleported
                      @load="onImageLoaded"
                    />
                  </div>
                  <div v-if="!m.pending" class="msg__meta">由 {{ modelLabel(m.model) }} 生成</div>
                </template>

                <template v-else>
                  <!-- 思维链 -->
                  <div v-if="m.reasoning || (m.streaming && thinking)" class="reason">
                    <button type="button" class="reason__toggle" @click="toggleReason(m.id)">
                      <el-icon class="reason__arrow" :class="{ 'is-open': expanded[m.id] }" :size="12">
                        <ArrowRight />
                      </el-icon>
                      <span>{{ reasonTitle(m) }}</span>
                    </button>
                    <div v-show="expanded[m.id]" class="reason__body">{{ m.reasoning || '正在思考…' }}</div>
                  </div>

                  <!-- 正文 -->
                  <div
                    v-if="m.content || m.streaming"
                    class="msg__content md"
                    @click="onMdClick"
                    v-html="renderMarkdown(m.content)"
                  />
                  <div v-if="m.streaming && !m.content" class="typing">
                    <i /><i /><i />
                  </div>

                  <!-- 错误 -->
                  <div v-if="m.errorText" class="msg__err">
                    <span>{{ m.errorText }}</span>
                    <button type="button" class="msg__retry" @click="retryAfterError">
                      <el-icon :size="13"><Refresh /></el-icon>
                      重试
                    </button>
                  </div>

                  <!-- 操作栏 -->
                  <div v-if="!m.streaming && m.content" class="msg__actions">
                    <el-tooltip content="复制" placement="top" :show-after="400">
                      <button type="button" class="msg__act" @click="copyMessage(m)">
                        <el-icon :size="14"><CopyDocument /></el-icon>
                      </button>
                    </el-tooltip>
                    <el-tooltip
                      v-if="m.id === lastAssistantId && !streaming"
                      content="重新生成"
                      placement="top"
                      :show-after="400"
                    >
                      <button type="button" class="msg__act" @click="regenerate">
                        <el-icon :size="14"><Refresh /></el-icon>
                      </button>
                    </el-tooltip>
                  </div>
                </template>
              </div>
            </template>
          </div>
        </div>
      </div>

      <!-- 输入区 -->
      <div class="ai-composer-wrap">
        <div class="ai-composer" :class="{ 'is-focus': inputFocused }">
          <div v-if="attached.length" class="attach-list">
            <div v-for="img in attached" :key="img.hash" class="attach-item">
              <img :src="img.thumbUrl || img.url" alt="待发送图片" />
              <button type="button" class="attach-item__rm" @click="removeAttached(img.hash)">
                <el-icon :size="10"><Close /></el-icon>
              </button>
            </div>
          </div>

          <textarea
            ref="textareaEl"
            v-model="draft"
            class="ai-composer__input"
            :placeholder="placeholder"
            rows="1"
            @focus="inputFocused = true"
            @blur="inputFocused = false"
            @input="autoGrow"
            @keydown="onKeydown"
          />

          <div class="ai-composer__bar">
            <div class="ai-composer__left">
              <!-- 模型选择 -->
              <el-popover v-model:visible="modelMenuVisible" placement="top-start" :width="330" trigger="click" popper-class="ai-model-popper">
                <template #reference>
                  <button type="button" class="chip chip--model">
                    <el-icon :size="14"><MagicStick /></el-icon>
                    <span class="chip__label">{{ currentModel?.label || '选择模型' }}</span>
                    <el-icon :size="12"><ArrowDown /></el-icon>
                  </button>
                </template>
                <div class="model-panel">
                  <div class="model-panel__title">语言模型</div>
                  <button
                    v-for="m in chatModels"
                    :key="m.id"
                    type="button"
                    class="model-opt"
                    :class="{ 'is-active': m.id === modelId }"
                    @click="pickModel(m.id)"
                  >
                    <span class="model-opt__name">{{ m.label }}</span>
                    <span class="model-opt__tags">
                      <span v-if="m.vision" class="tag">识图</span>
                      <span v-if="m.thinking" class="tag">思考</span>
                    </span>
                    <el-icon v-if="m.id === modelId" class="model-opt__check" :size="14"><Check /></el-icon>
                  </button>
                  <template v-if="imageModels.length">
                    <div class="model-panel__title model-panel__title--gap">图片生成</div>
                    <button
                      v-for="m in imageModels"
                      :key="m.id"
                      type="button"
                      class="model-opt"
                      :class="{ 'is-active': m.id === modelId }"
                      @click="pickModel(m.id)"
                    >
                      <span class="model-opt__name">{{ m.label }}</span>
                      <span class="model-opt__tags"><span class="tag tag--img">生图</span></span>
                      <el-icon v-if="m.id === modelId" class="model-opt__check" :size="14"><Check /></el-icon>
                    </button>
                  </template>
                </div>
              </el-popover>

              <!-- 深度思考开关 -->
              <button
                v-if="!isImageMode && currentModel?.thinking"
                type="button"
                class="chip"
                :class="{ 'is-on': thinking }"
                @click="thinking = !thinking"
              >
                <el-icon :size="14"><Opportunity /></el-icon>
                <span>深度思考</span>
              </button>

              <!-- 上传图片（视觉模型） -->
              <button
                v-if="!isImageMode && currentModel?.vision"
                type="button"
                class="chip"
                :disabled="uploading"
                @click="pickImage"
              >
                <el-icon :size="14" :class="{ 'is-loading': uploading }">
                  <component :is="uploading ? Loading : Picture" />
                </el-icon>
                <span>图片</span>
              </button>

              <!-- 生图尺寸 -->
              <el-dropdown v-if="isImageMode" trigger="click" @command="onPickSize">
                <button type="button" class="chip">
                  <span>{{ sizeLabel(imageSize) }}</span>
                  <el-icon :size="12"><ArrowDown /></el-icon>
                </button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-for="s in sizeOptions" :key="s.value" :command="s.value">
                      {{ s.label }}
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>

            <div class="ai-composer__right">
              <span class="ai-composer__hint">Enter 发送 · Shift + Enter 换行</span>
              <button v-if="!streaming" type="button" class="ai-send" :disabled="!canSend" @click="send">
                <el-icon :size="17"><Promotion /></el-icon>
              </button>
              <button v-else type="button" class="ai-send ai-send--stop" title="停止生成" @click="stop">
                <span class="ai-send__square" />
              </button>
            </div>
          </div>
        </div>
        <div class="ai-composer__tip">内容由 AI 生成，请仔细甄别</div>
      </div>

      <input ref="imgInput" type="file" accept="image/*" multiple hidden @change="onPickImages" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowDown,
  ArrowRight,
  ChatLineRound,
  Check,
  Close,
  CopyDocument,
  Delete,
  EditPen,
  Loading,
  MagicStick,
  Opportunity,
  Picture,
  Plus,
  Promotion,
  Refresh
} from '@element-plus/icons-vue'

import { uploadFile } from '@/api/file'
import {
  deleteAIConversation,
  generateAIImage,
  getAIConversation,
  listAIConversations,
  listAIModels,
  streamAIChat,
  updateAIConversation
} from '@/api/ai'
import { renderMarkdown } from '@/utils/markdown'
import type {
  AIChatEvent,
  AIConversationItem,
  AIImageItem,
  AIMessageItem,
  AIModelItem
} from '@/types'

type UIMessage = AIMessageItem & {
  streaming?: boolean
  pending?: boolean
  errorText?: string
}

interface Suggestion {
  title: string
  desc: string
  prompt: string
}

const models = ref<AIModelItem[]>([])
const modelId = ref('')
const convs = ref<AIConversationItem[]>([])
const activeId = ref<number | null>(null)
const messages = ref<UIMessage[]>([])
const draft = ref('')
const thinking = ref(true)
const imageSize = ref('1024x1024')
const attached = ref<AIImageItem[]>([])
const uploading = ref(false)
const streaming = ref(false)
const loadingConv = ref(false)
const inputFocused = ref(false)
const modelMenuVisible = ref(false)
const expanded = reactive<Record<number, boolean>>({})
const scrollEl = ref<HTMLElement | null>(null)
const textareaEl = ref<HTMLTextAreaElement | null>(null)
const imgInput = ref<HTMLInputElement | null>(null)

let abortCtrl: AbortController | null = null
let tempSeq = -1
let autoScroll = true
let scrollTimer: number | null = null

const sizeOptions = [
  { label: '1:1 方图 · 1024', value: '1024x1024' },
  { label: '16:9 横图 · 1280×720', value: '1280x720' },
  { label: '9:16 竖图 · 720×1280', value: '720x1280' },
  { label: '9:16 竖图 · 768×1344', value: '768x1344' },
  { label: '2:1 宽图 · 1440×720', value: '1440x720' }
]

const chatModels = computed(() => models.value.filter((m) => m.category === 'chat'))
const imageModels = computed(() => models.value.filter((m) => m.category === 'image'))
const currentModel = computed(() => models.value.find((m) => m.id === modelId.value) || null)
const isImageMode = computed(() => currentModel.value?.category === 'image')
const activeConv = computed(() => convs.value.find((c) => c.id === activeId.value) || null)
const activeTitle = computed(() => activeConv.value?.title || '新对话')
const canSend = computed(() => {
  if (streaming.value || uploading.value) return false
  if (isImageMode.value) return draft.value.trim().length > 0
  return draft.value.trim().length > 0 || attached.value.length > 0
})
const placeholder = computed(() =>
  isImageMode.value
    ? '描述你想生成的画面，例如：清晨薄雾中的江南水乡，水墨画风格'
    : '给青鸟 AI 发消息，Enter 发送，Shift + Enter 换行'
)
const lastAssistantId = computed(() => {
  const last = messages.value[messages.value.length - 1]
  return last && last.role === 'assistant' && last.kind === 'text' ? last.id : 0
})

const textSuggestions: Suggestion[] = [
  {
    title: '解释技术概念',
    desc: '什么是 HTTP 长轮询？和 WebSocket 有何区别？',
    prompt: '什么是 HTTP 长轮询？它和 WebSocket 有什么区别？请分点说明，并给出适用场景。'
  },
  {
    title: '写一份周报',
    desc: '帮我起草一份结构清晰的工作周报',
    prompt: '请帮我写一份本周工作周报，包含本周完成、进行中、下周计划和风险四个部分，语言简洁专业。'
  },
  {
    title: '润色一段文字',
    desc: '让表达更精炼、更有条理',
    prompt: '请帮我润色下面这段话，让它更精炼、更有条理，并指出修改点：\n\n'
  },
  {
    title: '写一段代码',
    desc: '用 JavaScript 实现防抖函数',
    prompt: '请用 JavaScript 实现一个 debounce 防抖函数，支持 immediate 选项，并给出使用示例和注意事项。'
  }
]

const imageSuggestions: Suggestion[] = [
  {
    title: '扁平插画',
    desc: '雪山之巅的蓝色青鸟',
    prompt: '一只站在雪山之巅的蓝色青鸟，扁平插画风格，干净的构图，柔和的光线'
  },
  {
    title: '国风水墨',
    desc: '江南水乡的清晨薄雾',
    prompt: '清晨薄雾中的江南水乡，小桥流水与白墙黛瓦，水墨画风格，留白充足'
  },
  {
    title: '产品海报',
    desc: '极简风格的咖啡品牌海报',
    prompt: '极简风格的咖啡品牌宣传海报，暖色调，留白构图，高级质感，画面中不要出现文字'
  },
  {
    title: '治愈头像',
    desc: '戴耳机听歌的小熊猫',
    prompt: '一只戴着耳机听歌的小熊猫，治愈系卡通头像，圆形构图，柔和配色'
  }
]

const suggestions = computed(() => (isImageMode.value ? imageSuggestions : textSuggestions))

function modelLabel(id: string): string {
  return models.value.find((m) => m.id === id)?.label || id
}

function sizeLabel(v: string): string {
  return sizeOptions.find((s) => s.value === v)?.label.split(' · ')[0] || v
}

function reasonTitle(m: UIMessage): string {
  if (m.streaming) {
    return m.reasoning ? '正在深度思考…' : '深度思考中…'
  }
  return '已深度思考'
}

function toggleReason(id: number) {
  expanded[id] = !expanded[id]
}

function clearExpanded() {
  for (const k of Object.keys(expanded)) delete expanded[Number(k)]
}

// ---------- 加载 ----------

async function init() {
  try {
    const [cat, list] = await Promise.all([
      listAIModels(),
      listAIConversations().catch(() => ({ list: [] as AIConversationItem[] }))
    ])
    models.value = cat.models
    convs.value = list.list || []
    const savedModel = localStorage.getItem('im.ai.model') || ''
    if (savedModel && models.value.some((m) => m.id === savedModel)) {
      modelId.value = savedModel
    } else {
      modelId.value = cat.defaultChatModel || chatModels.value[0]?.id || cat.defaultImageModel || ''
    }
    const savedActive = Number(localStorage.getItem('im.ai.active') || 0)
    if (savedActive && convs.value.some((c) => c.id === savedActive)) {
      await openConversation(savedActive, false)
    }
  } catch (e) {
    ElMessage.error((e as Error).message || 'AI 服务加载失败')
  }
}

async function openConversation(id: number, remember = true) {
  if (streaming.value) stop()
  if (activeId.value === id && !remember) {
    // 首次进入已加载
  }
  activeId.value = id
  loadingConv.value = true
  clearExpanded()
  try {
    const detail = await getAIConversation(id)
    messages.value = detail.messages.map((m) => ({ ...m, images: m.images || [] }))
    const conv = convs.value.find((c) => c.id === id)
    if (conv) Object.assign(conv, detail.conversation)
    const m = models.value.find((x) => x.id === detail.conversation.model)
    if (m) {
      modelId.value = m.id
      localStorage.setItem('im.ai.model', m.id)
      if (m.category === 'image') attached.value = []
    }
    if (remember) localStorage.setItem('im.ai.active', String(id))
    autoScroll = true
    await scrollToBottom(true)
  } catch (e) {
    ElMessage.error((e as Error).message || '加载对话失败')
    if ((e as { code?: number }).code === 60002) newChat()
  } finally {
    loadingConv.value = false
  }
}

function newChat() {
  if (streaming.value) stop()
  activeId.value = null
  messages.value = []
  draft.value = ''
  attached.value = []
  clearExpanded()
  localStorage.removeItem('im.ai.active')
  if (isImageMode.value) {
    const def = chatModels.value.find((m) => m.default)?.id || chatModels.value[0]?.id
    if (def) modelId.value = def
  }
  nextTick(() => textareaEl.value?.focus())
}

async function pickModel(id: string) {
  modelMenuVisible.value = false
  if (id === modelId.value) return
  modelId.value = id
  localStorage.setItem('im.ai.model', id)
  const m = models.value.find((x) => x.id === id)
  if (m?.category === 'image') attached.value = []
  if (activeId.value) {
    try {
      const updated = await updateAIConversation(activeId.value, { model: id })
      const c = convs.value.find((x) => x.id === activeId.value)
      if (c) Object.assign(c, updated)
    } catch {
      /* 模型会在下次发消息时同步 */
    }
  }
  nextTick(() => textareaEl.value?.focus())
}

function onPickSize(v: string | number) {
  imageSize.value = String(v)
}

// ---------- 滚动 ----------

function onScroll() {
  const el = scrollEl.value
  if (!el) return
  autoScroll = el.scrollHeight - el.scrollTop - el.clientHeight < 100
}

async function scrollToBottom(force = false) {
  await nextTick()
  const el = scrollEl.value
  if (!el) return
  if (force || autoScroll) {
    autoScroll = true
    el.scrollTop = el.scrollHeight
  }
}

function scrollIfNeeded(force = false) {
  if (scrollTimer) return
  scrollTimer = window.setTimeout(() => {
    scrollTimer = null
    void scrollToBottom(force)
  }, 60)
}

/** 图片是异步加载的，撑开高度后需要再滚一次底 */
function onImageLoaded() {
  void scrollToBottom(true)
}

// ---------- 输入 ----------

function autoGrow() {
  const el = textareaEl.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${Math.min(el.scrollHeight, 200)}px`
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    if (!streaming.value) void send()
  }
}

function applySuggestion(prompt: string) {
  if (streaming.value) return
  draft.value = prompt
  autoGrow()
  void send()
}

function pickImage() {
  if (uploading.value) return
  imgInput.value?.click()
}

async function onPickImages(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (!files.length) return
  uploading.value = true
  try {
    for (const f of files) {
      if (attached.value.length >= 4) {
        ElMessage.warning('一次最多附带 4 张图片')
        break
      }
      if (!f.type.startsWith('image/')) {
        ElMessage.warning('仅支持图片文件')
        continue
      }
      if (f.size > 10 * 1024 * 1024) {
        ElMessage.warning('单张图片不能超过 10MB')
        continue
      }
      const item = await uploadFile(f, 'image')
      if (!attached.value.some((x) => x.hash === item.hash)) {
        attached.value.push({
          hash: item.hash,
          url: item.url,
          thumbUrl: item.thumbUrl,
          width: item.width,
          height: item.height
        })
      }
    }
  } catch (err) {
    ElMessage.error((err as Error).message || '图片上传失败')
  } finally {
    uploading.value = false
  }
}

function removeAttached(hash: string) {
  attached.value = attached.value.filter((x) => x.hash !== hash)
}

// ---------- 发送 ----------

async function send() {
  if (!canSend.value) return
  const text = draft.value.trim()
  if (isImageMode.value) {
    if (!text) return
    draft.value = ''
    autoGrow()
    await generateImage(text)
    return
  }
  const imgs = attached.value.slice()
  draft.value = ''
  attached.value = []
  autoGrow()
  await sendChat(text, imgs, false)
}

async function generateImage(prompt: string) {
  const tempUser = tempSeq--
  const tempAssistant = tempSeq--
  const now = new Date().toISOString()
  messages.value.push({
    id: tempUser,
    conversationId: activeId.value || 0,
    role: 'user',
    kind: 'text',
    content: prompt,
    model: '',
    images: [],
    status: 'ok',
    createdAt: now
  })
  messages.value.push({
    id: tempAssistant,
    conversationId: activeId.value || 0,
    role: 'assistant',
    kind: 'image',
    content: '',
    model: modelId.value,
    images: [],
    status: 'ok',
    createdAt: now,
    pending: true
  })
  streaming.value = true
  autoScroll = true
  await scrollToBottom(true)
  try {
    const resp = await generateAIImage({
      conversationId: activeId.value || undefined,
      prompt,
      model: modelId.value,
      size: imageSize.value
    })
    if (activeId.value === null) {
      activeId.value = resp.conversationId
      localStorage.setItem('im.ai.active', String(resp.conversationId))
    }
    const uIdx = messages.value.findIndex((m) => m.id === tempUser)
    if (uIdx >= 0) messages.value[uIdx] = { ...messages.value[uIdx], ...resp.userMessage }
    const aIdx = messages.value.findIndex((m) => m.id === tempAssistant)
    if (aIdx >= 0) {
      messages.value[aIdx] = { ...resp.assistantMessage, images: resp.assistantMessage.images || [] }
    }
    const finished = new Date().toISOString()
    const existing = convs.value.find((c) => c.id === resp.conversationId)
    if (existing) {
      existing.title = resp.title || existing.title
      existing.model = resp.model
      existing.lastMessageAt = finished
      convs.value = [existing, ...convs.value.filter((c) => c.id !== existing.id)]
    } else {
      convs.value.unshift({
        id: resp.conversationId,
        title: resp.title || '新对话',
        model: resp.model,
        lastMessageAt: finished,
        createdAt: finished
      })
    }
    autoScroll = true
    await scrollToBottom(true)
  } catch (e) {
    messages.value = messages.value.filter((m) => m.id !== tempAssistant && m.id !== tempUser)
    if (!draft.value) {
      draft.value = prompt
      await nextTick()
      autoGrow()
    }
    ElMessage.error((e as Error).message || '图片生成失败')
  } finally {
    streaming.value = false
  }
}

async function sendChat(text: string, imgs: AIImageItem[], regenerate: boolean) {
  const tempUser = tempSeq--
  const tempAssistant = tempSeq--
  const now = new Date().toISOString()
  if (!regenerate) {
    messages.value.push({
      id: tempUser,
      conversationId: activeId.value || 0,
      role: 'user',
      kind: 'text',
      content: text,
      model: '',
      images: imgs,
      status: 'ok',
      createdAt: now
    })
  }
  messages.value.push({
    id: tempAssistant,
    conversationId: activeId.value || 0,
    role: 'assistant',
    kind: 'text',
    content: '',
    reasoning: '',
    model: modelId.value,
    images: [],
    status: 'ok',
    createdAt: now,
    streaming: true
  })
  if (currentModel.value?.thinking && thinking.value) {
    expanded[tempAssistant] = true
  }
  streaming.value = true
  abortCtrl = new AbortController()
  autoScroll = true
  await scrollToBottom(true)

  try {
    await streamAIChat(
      {
        conversationId: activeId.value || undefined,
        content: regenerate ? undefined : text,
        model: modelId.value,
        thinking: currentModel.value?.thinking ? thinking.value : undefined,
        imageHashes: regenerate ? undefined : imgs.map((i) => i.hash),
        regenerate
      },
      (ev) => handleEvent(ev, tempUser, tempAssistant),
      abortCtrl.signal
    )
    const cur = messages.value.find((m) => m.id === tempAssistant)
    if (cur && cur.streaming) cur.streaming = false
  } catch (err) {
    const e = err as Error & { code?: number }
    const cur = messages.value.find((m) => m.id === tempAssistant)
    if (e?.name === 'AbortError') {
      if (cur) cur.streaming = false
      // 停止生成后以后端落库结果为准（已生成片段会保存）
      const cid = activeId.value
      if (cid) {
        window.setTimeout(() => {
          if (!streaming.value) void syncConversation(cid)
        }, 400)
      }
    } else {
      if (cur) {
        cur.streaming = false
        if (!cur.content) {
          cur.errorText = e?.message || '生成失败，请重试'
          cur.status = 'error'
        }
      }
      if ((e as { code?: number })?.code !== 60003 || cur?.content) {
        ElMessage.error(e?.message || 'AI 请求失败')
      }
    }
  } finally {
    streaming.value = false
    abortCtrl = null
  }
}

function handleEvent(ev: AIChatEvent, tempUser: number, tempAssistant: number) {
  switch (ev.type) {
    case 'conversation': {
      if (ev.conversationId) {
        if (activeId.value === null) {
          activeId.value = ev.conversationId
          localStorage.setItem('im.ai.active', String(ev.conversationId))
          const t = new Date().toISOString()
          if (!convs.value.some((c) => c.id === ev.conversationId)) {
            convs.value.unshift({
              id: ev.conversationId,
              title: ev.title || '新对话',
              model: ev.model || modelId.value,
              lastMessageAt: t,
              createdAt: t
            })
          }
        }
        for (const m of messages.value) {
          if (m.id === tempUser || m.id === tempAssistant) m.conversationId = ev.conversationId
        }
      }
      break
    }
    case 'user_message': {
      if (ev.message) {
        const idx = messages.value.findIndex((m) => m.id === tempUser)
        if (idx >= 0) {
          messages.value[idx] = { ...messages.value[idx], ...ev.message, images: ev.message.images || [] }
        }
      }
      break
    }
    case 'reasoning': {
      const m = messages.value.find((x) => x.id === tempAssistant)
      if (m) {
        m.reasoning = (m.reasoning || '') + (ev.delta || '')
        if (!expanded[tempAssistant]) expanded[tempAssistant] = true
      }
      scrollIfNeeded()
      break
    }
    case 'content': {
      const m = messages.value.find((x) => x.id === tempAssistant)
      if (m) m.content = (m.content || '') + (ev.delta || '')
      scrollIfNeeded()
      break
    }
    case 'done': {
      const m = messages.value.find((x) => x.id === tempAssistant)
      if (m && ev.message) {
        m.id = ev.message.id
        m.role = ev.message.role
        m.kind = ev.message.kind
        if (ev.message.content) m.content = ev.message.content
        if (ev.message.reasoning) m.reasoning = ev.message.reasoning
        m.model = ev.message.model || m.model
        m.images = ev.message.images || m.images
        m.status = ev.message.status || m.status
        m.createdAt = ev.message.createdAt || m.createdAt
        m.conversationId = ev.message.conversationId || m.conversationId
      }
      if (m) m.streaming = false
      if (ev.title) {
        const c = convs.value.find((x) => x.id === ev.conversationId)
        if (c) {
          c.title = ev.title
          c.lastMessageAt = new Date().toISOString()
          convs.value = [c, ...convs.value.filter((x) => x.id !== c.id)]
        }
      }
      scrollIfNeeded(true)
      break
    }
    case 'error': {
      const m = messages.value.find((x) => x.id === tempAssistant)
      if (m) {
        m.streaming = false
        if (!m.content) {
          m.errorText = ev.error || 'AI 生成失败'
          m.status = 'error'
        }
      }
      ElMessage.error(ev.error || 'AI 服务异常')
      break
    }
    default:
      break
  }
}

function stop() {
  abortCtrl?.abort()
}

async function syncConversation(id: number) {
  try {
    const detail = await getAIConversation(id)
    if (activeId.value !== id || streaming.value) return
    messages.value = detail.messages.map((m) => ({ ...m, images: m.images || [] }))
    const c = convs.value.find((x) => x.id === id)
    if (c) Object.assign(c, detail.conversation)
    await scrollToBottom(true)
  } catch {
    /* ignore */
  }
}

async function regenerate() {
  if (streaming.value || !activeId.value) return
  let idx = messages.value.length - 1
  while (idx >= 0 && messages.value[idx].role === 'assistant') idx--
  if (idx < 0) return
  messages.value = messages.value.slice(0, idx + 1)
  await sendChat('', [], true)
}

async function retryAfterError() {
  if (streaming.value) return
  const last = messages.value[messages.value.length - 1]
  if (!last || last.role !== 'assistant') return
  messages.value.pop()
  await regenerate()
}

// ---------- 会话操作 ----------

async function renameConversation(c: AIConversationItem) {
  try {
    const { value } = await ElMessageBox.prompt('给这段对话起个名字', '重命名', {
      inputValue: c.title,
      confirmButtonText: '保存',
      cancelButtonText: '取消',
      inputValidator: (v: string) => (v && v.trim() ? true : '标题不能为空')
    })
    const title = (value || '').trim()
    if (!title) return
    const updated = await updateAIConversation(c.id, { title })
    const local = convs.value.find((x) => x.id === c.id)
    if (local) Object.assign(local, updated)
    ElMessage.success('已重命名')
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') {
      ElMessage.error((e as Error)?.message || '重命名失败')
    }
  }
}

async function removeConversation(c: AIConversationItem) {
  try {
    await ElMessageBox.confirm(`删除「${c.title || '新对话'}」后不可恢复，确定删除吗？`, '删除对话', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }
  try {
    if (activeId.value === c.id && streaming.value) stop()
    await deleteAIConversation(c.id)
    convs.value = convs.value.filter((x) => x.id !== c.id)
    if (activeId.value === c.id) newChat()
    ElMessage.success('已删除')
  } catch (e) {
    ElMessage.error((e as Error).message || '删除失败')
  }
}

// ---------- 杂项 ----------

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch {
    ElMessage.error('复制失败，请手动选择文本复制')
  }
}

function copyMessage(m: UIMessage) {
  if (m.content) void copyText(m.content)
}

function onMdClick(e: MouseEvent) {
  const target = e.target as HTMLElement
  const btn = target.closest('.md-copy') as HTMLElement | null
  if (!btn) return
  const pre = btn.closest('pre')
  const code = pre?.querySelector('code')?.textContent || ''
  if (code) void copyText(code)
}

onMounted(() => {
  void init()
})
</script>

<style scoped lang="scss">
.ai-page {
  display: flex;
  width: 100%;
  height: 100%;
  min-width: 0;
  background: var(--im-bg-card);
}

/* ---------- 左侧会话列表 ---------- */
.ai-side {
  width: 252px;
  flex: 0 0 252px;
  display: flex;
  flex-direction: column;
  padding: 18px 12px 12px;
  background: var(--im-bg-page);
  border-right: 1px solid var(--im-divider);

  &__brand {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 6px 14px;
  }

  &__name {
    font-size: 16px;
    font-weight: 600;
    color: var(--im-text-1);
    letter-spacing: 0.2px;
  }

  &__list {
    flex: 1;
    overflow-y: auto;
    margin: 12px -4px 0;
    padding: 0 4px;
  }

  &__empty {
    padding: 24px 8px;
    text-align: center;
    font-size: 12px;
    color: var(--im-text-3);
  }

  &__foot {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 10px 6px 2px;
    font-size: 11px;
    color: var(--im-text-3);
  }

  &__foot-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--im-success);
    flex: none;
  }
}

.ai-logo {
  width: 28px;
  height: 28px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  background: linear-gradient(135deg, #4f7cff 0%, #7b5cff 100%);
  box-shadow: 0 2px 8px rgba(79, 124, 255, 0.35);
}

.ai-new {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 38px;
  margin: 0 2px;
  border-radius: 12px;
  border: 1px solid var(--im-border);
  background: var(--im-bg-card);
  color: var(--im-text-1);
  font-size: 13px;
  cursor: pointer;
  transition: border-color 0.15s ease, color 0.15s ease, box-shadow 0.15s ease;

  &:hover {
    border-color: var(--im-primary);
    color: var(--im-primary);
    box-shadow: 0 2px 8px rgba(51, 112, 255, 0.12);
  }
}

.ai-conv {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 10px;
  height: 38px;
  margin-bottom: 2px;
  border-radius: 10px;
  color: var(--im-text-2);
  font-size: 13px;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;

  &:hover {
    background: rgba(31, 35, 41, 0.05);
    color: var(--im-text-1);
  }

  &.is-active {
    background: var(--im-bg-card);
    color: var(--im-text-1);
    font-weight: 500;
    box-shadow: var(--im-shadow-card);

    .ai-conv__icon {
      color: var(--im-primary);
    }
  }

  &__icon {
    flex: none;
    color: var(--im-text-3);
  }

  &__title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  &__ops {
    display: none;
    align-items: center;
    gap: 2px;
    flex: none;
  }

  &:hover &__ops {
    display: flex;
  }

  &:hover &__title {
    padding-right: 0;
  }

  &__op {
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--im-text-3);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;

    &:hover {
      background: rgba(31, 35, 41, 0.08);
      color: var(--im-text-1);
    }

    &--danger:hover {
      background: rgba(245, 74, 69, 0.1);
      color: var(--im-danger);
    }
  }
}

/* ---------- 主区域 ---------- */
.ai-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  height: 100%;
}

.ai-header {
  height: 56px;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  border-bottom: 1px solid var(--im-divider);

  &__title {
    font-size: 15px;
    font-weight: 600;
    color: var(--im-text-1);
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  &__badge {
    flex: none;
    font-size: 11px;
    color: var(--im-text-3);
    padding: 3px 10px;
    border-radius: 999px;
    background: var(--im-bg-page);
  }
}

.ai-body {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  user-select: text;
}

.ai-loading {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--im-text-3);
}

/* 欢迎页 */
.ai-welcome {
  max-width: 720px;
  margin: 0 auto;
  padding: 9vh 24px 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;

  &__logo {
    width: 60px;
    height: 60px;
    border-radius: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    background: linear-gradient(135deg, #4f7cff 0%, #7b5cff 100%);
    box-shadow: 0 8px 24px rgba(79, 124, 255, 0.3);
    margin-bottom: 18px;
  }

  &__title {
    margin: 0 0 8px;
    font-size: 26px;
    font-weight: 600;
    color: var(--im-text-1);
    letter-spacing: 0.3px;
  }

  &__sub {
    margin: 0 0 30px;
    font-size: 14px;
    color: var(--im-text-2);
  }

  &__cards {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
}

.ai-suggest {
  text-align: left;
  padding: 14px 16px;
  border-radius: 14px;
  border: 1px solid var(--im-divider);
  background: var(--im-bg-card);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 4px;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, transform 0.15s ease;

  &:hover {
    border-color: rgba(51, 112, 255, 0.45);
    box-shadow: 0 4px 14px rgba(51, 112, 255, 0.1);
    transform: translateY(-1px);
  }

  &__title {
    font-size: 14px;
    font-weight: 600;
    color: var(--im-text-1);
  }

  &__desc {
    font-size: 12px;
    line-height: 1.55;
    color: var(--im-text-3);
  }
}

/* 消息流 */
.ai-thread {
  max-width: 800px;
  margin: 0 auto;
  padding: 24px 24px 12px;
  display: flex;
  flex-direction: column;
  gap: 22px;
}

.msg {
  display: flex;
  gap: 12px;
  min-width: 0;

  &--user {
    justify-content: flex-end;
  }

  &__user-col {
    max-width: 78%;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 6px;
  }

  &__bubble {
    padding: 10px 16px;
    border-radius: 18px 18px 4px 18px;
    background: #edf2ff;
    color: var(--im-text-1);
    font-size: 14px;
    line-height: 1.65;
    white-space: pre-wrap;
    word-break: break-word;
  }

  &__user-images {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    justify-content: flex-end;
  }

  &__user-img {
    width: 92px;
    height: 92px;
    border-radius: 12px;
    overflow: hidden;
    cursor: pointer;
  }

  &__avatar {
    width: 30px;
    height: 30px;
    flex: none;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    background: linear-gradient(135deg, #4f7cff 0%, #7b5cff 100%);
    margin-top: 2px;
  }

  &__main {
    flex: 1;
    min-width: 0;
    padding-top: 2px;
  }

  &__meta {
    margin-top: 6px;
    font-size: 11px;
    color: var(--im-text-3);
  }

  &__content {
    font-size: 14.5px;
    line-height: 1.75;
    color: var(--im-text-1);
    word-break: break-word;
  }

  &__actions {
    display: flex;
    gap: 4px;
    margin-top: 8px;
    opacity: 0;
    transition: opacity 0.15s ease;
  }

  &:hover &__actions {
    opacity: 1;
  }

  &__act {
    width: 26px;
    height: 26px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--im-text-3);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;

    &:hover {
      background: rgba(31, 35, 41, 0.06);
      color: var(--im-text-1);
    }
  }

  &__err {
    margin-top: 6px;
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 13px;
    color: var(--im-danger);
  }

  &__retry {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    border: 1px solid rgba(245, 74, 69, 0.35);
    background: transparent;
    color: var(--im-danger);
    border-radius: 8px;
    padding: 3px 10px;
    font-size: 12px;
    cursor: pointer;

    &:hover {
      background: rgba(245, 74, 69, 0.06);
    }
  }
}

/* 思维链 */
.reason {
  margin-bottom: 10px;
  padding-left: 10px;
  border-left: 2px solid rgba(31, 35, 41, 0.08);

  &__toggle {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    border: none;
    background: transparent;
    padding: 2px 0;
    font-size: 12.5px;
    color: var(--im-text-3);
    cursor: pointer;

    &:hover {
      color: var(--im-text-2);
    }
  }

  &__arrow {
    transition: transform 0.18s ease;

    &.is-open {
      transform: rotate(90deg);
    }
  }

  &__body {
    margin-top: 6px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--im-bg-page);
    color: var(--im-text-2);
    font-size: 12.5px;
    line-height: 1.7;
    white-space: pre-wrap;
    word-break: break-word;
    max-height: 260px;
    overflow-y: auto;
  }
}

.typing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;

  i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--im-text-3);
    opacity: 0.5;
    animation: ai-bounce 1.2s infinite ease-in-out;

    &:nth-child(2) {
      animation-delay: 0.15s;
    }

    &:nth-child(3) {
      animation-delay: 0.3s;
    }
  }
}

@keyframes ai-bounce {
  0%,
  60%,
  100% {
    transform: translateY(0);
    opacity: 0.4;
  }

  30% {
    transform: translateY(-4px);
    opacity: 0.9;
  }
}

/* 文生图结果 */
.gen-pending {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 14px 18px;
  border-radius: 14px;
  background: var(--im-bg-page);
  color: var(--im-text-2);
  font-size: 13px;
}

.gen-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.gen-img {
  max-width: 420px;
  max-height: 420px;
  min-width: 160px;
  border-radius: 14px;
  overflow: hidden;
  cursor: zoom-in;
  background: var(--im-bg-page);
}

/* 输入区 */
.ai-composer-wrap {
  flex: none;
  padding: 8px 24px 14px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0) 0%, var(--im-bg-card) 42%);
}

.ai-composer {
  max-width: 800px;
  margin: 0 auto;
  padding: 12px 14px 10px;
  border-radius: 22px;
  border: 1px solid var(--im-border);
  background: var(--im-bg-card);
  box-shadow: 0 4px 20px rgba(31, 35, 41, 0.06);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;

  &.is-focus {
    border-color: rgba(51, 112, 255, 0.55);
    box-shadow: 0 6px 24px rgba(51, 112, 255, 0.12);
  }

  &__input {
    width: 100%;
    border: none;
    outline: none;
    resize: none;
    background: transparent;
    font-family: inherit;
    font-size: 14px;
    line-height: 1.65;
    color: var(--im-text-1);
    max-height: 200px;
    padding: 0 4px;

    &::placeholder {
      color: var(--im-text-3);
    }
  }

  &__bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    margin-top: 10px;
  }

  &__left {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    min-width: 0;
  }

  &__right {
    display: flex;
    align-items: center;
    gap: 10px;
    flex: none;
  }

  &__hint {
    font-size: 11px;
    color: var(--im-text-3);
    white-space: nowrap;
  }

  &__tip {
    max-width: 800px;
    margin: 8px auto 0;
    text-align: center;
    font-size: 11px;
    color: var(--im-text-3);
  }
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 10px;
  border-radius: 999px;
  border: 1px solid var(--im-divider);
  background: var(--im-bg-card);
  color: var(--im-text-2);
  font-size: 12.5px;
  cursor: pointer;
  white-space: nowrap;
  transition: border-color 0.15s ease, color 0.15s ease, background 0.15s ease;

  &:hover {
    border-color: var(--im-border);
    background: var(--im-bg-page);
    color: var(--im-text-1);
  }

  &.is-on {
    border-color: rgba(51, 112, 255, 0.4);
    background: var(--im-bg-active);
    color: var(--im-primary);
    font-weight: 500;
  }

  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  &__label {
    max-width: 190px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  &--model {
    color: var(--im-text-1);
    font-weight: 500;
  }
}

.ai-send {
  width: 34px;
  height: 34px;
  flex: none;
  border: none;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  background: linear-gradient(135deg, #4f7cff 0%, #7b5cff 100%);
  cursor: pointer;
  transition: opacity 0.15s ease, transform 0.15s ease, box-shadow 0.15s ease;
  box-shadow: 0 3px 10px rgba(79, 124, 255, 0.35);

  &:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 5px 14px rgba(79, 124, 255, 0.45);
  }

  &:disabled {
    opacity: 0.35;
    cursor: not-allowed;
    box-shadow: none;
  }

  &--stop {
    background: var(--im-text-1);
    box-shadow: none;

    &:hover {
      background: #33383f;
    }
  }

  &__square {
    width: 11px;
    height: 11px;
    border-radius: 2px;
    background: #fff;
  }
}

.attach-list {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  padding: 0 4px 10px;
}

.attach-item {
  position: relative;
  width: 56px;
  height: 56px;
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid var(--im-divider);

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  &__rm {
    position: absolute;
    top: 3px;
    right: 3px;
    width: 18px;
    height: 18px;
    border: none;
    border-radius: 50%;
    background: rgba(31, 35, 41, 0.6);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    padding: 0;

    &:hover {
      background: rgba(31, 35, 41, 0.85);
    }
  }
}

/* 模型选择面板 */
.model-panel {
  max-height: 380px;
  overflow-y: auto;
  padding: 2px;

  &__title {
    padding: 6px 8px 4px;
    font-size: 11px;
    color: var(--im-text-3);
    letter-spacing: 0.4px;

    &--gap {
      margin-top: 6px;
      border-top: 1px solid var(--im-divider);
      padding-top: 10px;
    }
  }
}

.model-opt {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  text-align: left;
  color: var(--im-text-1);
  font-size: 13px;

  &:hover {
    background: var(--im-bg-page);
  }

  &.is-active {
    background: var(--im-bg-active);
    color: var(--im-primary);
    font-weight: 500;
  }

  &__name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  &__tags {
    flex: none;
    display: flex;
    gap: 4px;
  }

  &__check {
    flex: none;
  }
}

.tag {
  font-size: 10px;
  line-height: 1;
  padding: 3px 6px;
  border-radius: 5px;
  background: var(--im-bg-page);
  color: var(--im-text-3);

  &--img {
    background: rgba(123, 92, 255, 0.1);
    color: #6b4ce6;
  }
}

/* Markdown 正文（v-html 渲染，需 :deep） */
.md {
  :deep(p) {
    margin: 0 0 10px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  :deep(h2),
  :deep(h3),
  :deep(h4),
  :deep(h5) {
    margin: 16px 0 8px;
    font-weight: 600;
    color: var(--im-text-1);
    line-height: 1.45;

    &:first-child {
      margin-top: 0;
    }
  }

  :deep(h2) {
    font-size: 17px;
  }

  :deep(h3) {
    font-size: 15.5px;
  }

  :deep(h4),
  :deep(h5) {
    font-size: 14.5px;
  }

  :deep(ul),
  :deep(ol) {
    margin: 0 0 10px;
    padding-left: 22px;

    li {
      margin: 3px 0;
    }
  }

  :deep(strong) {
    font-weight: 600;
    color: var(--im-text-1);
  }

  :deep(a) {
    color: var(--im-primary);
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }

  :deep(blockquote) {
    margin: 0 0 10px;
    padding: 6px 12px;
    border-left: 3px solid var(--im-border);
    color: var(--im-text-2);
    background: var(--im-bg-page);
    border-radius: 0 8px 8px 0;
  }

  :deep(hr) {
    border: none;
    border-top: 1px solid var(--im-divider);
    margin: 14px 0;
  }

  :deep(code) {
    font-family: 'JetBrains Mono', 'Cascadia Code', Consolas, monospace;
    font-size: 12.5px;
    padding: 1px 5px;
    border-radius: 5px;
    background: var(--im-bg-page);
    color: #c7254e;
  }

  :deep(.md-pre) {
    margin: 0 0 10px;
    border-radius: 12px;
    background: #1f2329;
    color: #e6e9ef;
    overflow: hidden;

    code {
      display: block;
      padding: 12px 14px;
      background: transparent;
      color: inherit;
      font-size: 12.5px;
      line-height: 1.65;
      overflow-x: auto;
      white-space: pre;
      border-radius: 0;
    }
  }

  :deep(.md-pre__bar) {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 12px;
    background: rgba(255, 255, 255, 0.06);
    font-size: 11px;
    color: #9aa3af;
  }

  :deep(.md-copy) {
    border: none;
    background: transparent;
    color: #c7ccd6;
    font-size: 11px;
    cursor: pointer;
    padding: 2px 6px;
    border-radius: 5px;

    &:hover {
      background: rgba(255, 255, 255, 0.1);
      color: #fff;
    }
  }

  :deep(.md-table-wrap) {
    margin: 0 0 10px;
    overflow-x: auto;
  }

  :deep(table) {
    border-collapse: collapse;
    width: 100%;
    font-size: 13px;

    th,
    td {
      border: 1px solid var(--im-divider);
      padding: 6px 10px;
      text-align: left;
    }

    th {
      background: var(--im-bg-page);
      font-weight: 600;
    }
  }

  :deep(img) {
    max-width: 100%;
    border-radius: 8px;
  }
}

/* 滚动条 */
.ai-side__list::-webkit-scrollbar,
.ai-body::-webkit-scrollbar,
.reason__body::-webkit-scrollbar,
.model-panel::-webkit-scrollbar {
  width: 6px;
}

.ai-side__list::-webkit-scrollbar-thumb,
.ai-body::-webkit-scrollbar-thumb,
.reason__body::-webkit-scrollbar-thumb,
.model-panel::-webkit-scrollbar-thumb {
  background: rgba(31, 35, 41, 0.14);
  border-radius: 3px;
}
</style>
