<script setup lang="ts">
import {
  ArrowLeft,
  ArrowUp,
  AudioLines,
  Check,
  LockKeyhole,
  PanelLeft,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  X,
} from '@lucide/vue'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useWiki } from '../composables/shared/useWiki'
import { useAnswerStyle } from '../composables/shared/useAnswerStyle'
import { useConversations } from '../composables/useConversations'
import { liveTranscript, openVoice, sendVoiceText } from '../services/voice'
import portrait from '../../../static/icons/melina/listening.png'
const { t, move } = useWiki()
const { style, choose: chooseStyle } = useAnswerStyle()
const styles = computed(() => [
  {
    id: 'moderate' as const,
    label: t('Moderado', 'Moderate'),
    hint: t('Respostas curtas e diretas.', 'Short, direct answers.'),
  },
  {
    id: 'descriptive' as const,
    label: t('Descritivo', 'Descriptive'),
    hint: t(
      'Respostas com motivo, números e alternativas.',
      'Answers with reasons, numbers and alternatives.',
    ),
  },
])
const {
  items,
  lines,
  selected,
  current,
  mode,
  title,
  failed,
  busy,
  run,
  read,
  refresh,
  save,
} = useConversations()
const filter = ref('')
const visible = computed(() =>
  items.value.filter((i) => i.title.toLowerCase().includes(filter.value.trim().toLowerCase()))
)
const date = (iso: string) =>
  new Date(iso).toLocaleString(t('pt-BR', 'en-US'), {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
const expanded = ref(innerWidth > 740)
const thread = ref<HTMLElement>()
const draft = ref('')
const alert = ref('')
const sending = ref(false)
const live = ref<Awaited<ReturnType<typeof liveTranscript>>>()
const calling = computed(() =>
  live.value?.status === 'connected' || live.value?.status === 'connecting'
)
const here = computed(() =>
  calling.value &&
  (!selected.value || selected.value === live.value?.conversation)
)
const typing = computed(() =>
  here.value && live.value?.provider === 'codex' && live.value.status === 'connected'
)
const messages = computed(() => [...lines.value, ...(here.value ? live.value?.messages ?? [] : [])])
let timer = 0
let disposed = false
let ended: string | undefined
async function poll() {
  try {
    const state = await liveTranscript()
    if (disposed) return
    if (calling.value && !['connected', 'connecting'].includes(state.status)) {
      // Show the finished call unless the player is reading another conversation.
      ended = selected.value || live.value?.conversation || ''
    }
    live.value = state
    if (ended !== undefined && !busy.value && mode.value === 'read') {
      const id = selected.value || ended
      ended = undefined
      await run(() => refresh(id))
    }
  } catch {
    live.value = undefined
  } finally {
    if (!disposed) timer = window.setTimeout(poll, calling.value ? 650 : 1800)
  }
}
onMounted(() => {
  void run(() => refresh())
  void poll()
})
onUnmounted(() => {
  disposed = true
  clearTimeout(timer)
})
function choose(id: string) {
  if (innerWidth <= 740) expanded.value = false
  if (!id) filter.value = ''
  void run(() => read(id))
}
let follow = true
function trackScroll() {
  const el = thread.value
  if (el) follow = el.scrollHeight - el.scrollTop - el.clientHeight < 64
}
function scroll() {
  if (thread.value) thread.value.scrollTop = thread.value.scrollHeight
}
watch(() => messages.value.at(-1)?.text, () => {
  if (follow) scroll()
}, { flush: 'post' })
watch(selected, () => {
  follow = true
  draft.value = ''
  alert.value = ''
})
async function open() {
  alert.value = ''
  try {
    await openVoice()
  } catch {
    alert.value = t('Não foi possível abrir a Melina.', 'Could not open Melina.')
  }
}
async function send() {
  if (!typing.value || !draft.value.trim() || sending.value) return
  sending.value = true
  alert.value = ''
  try {
    await sendVoiceText(draft.value.trim())
    draft.value = ''
  } catch {
    alert.value = t('Não foi possível enviar a mensagem.', 'Could not send message.')
  } finally {
    sending.value = false
  }
}
</script>
<template>
  <div class="workspace chat" @keydown.esc="mode='read';expanded=false">
    <aside v-if="expanded" class="threads">
      <button class="back" @click="move(-1)"><ArrowLeft/>Elden Guide</button>
      <button class="new-thread" :disabled="busy"
        @click="choose('')"><Plus/>{{ t('Nova conversa', 'New conversation') }}</button>
      <label
        class="find"><Search/><input v-model="filter" type="search" :placeholder="t('Buscar conversas','Search conversations')" :aria-label="t('Buscar conversas','Search conversations')"/></label>
      <div class="caption">{{ t('Histórico', 'History') }}</div>
      <div class="list">
        <button v-for="item in visible" :key="item.id" :disabled="busy"
          :aria-current="item.id===selected" :title="item.title" @click="choose(item.id)">
          <span>{{ item.title || 'Melina' }}</span>
          <small>{{ date(item.updated) }} · {{ item.count }} {{ t('mensagens', 'messages') }}</small>
        </button>
        <p
          v-if="!visible.length&&!busy">{{filter?t('Nenhuma conversa encontrada.','No matches.'):t('Suas chamadas aparecerão aqui.','Your calls will appear here.')}}</p>
      </div>
      <small
        class="local"><LockKeyhole/>{{ t('Histórico neste dispositivo', 'History on this device') }}</small>
    </aside>
    <button v-if="expanded" class="veil" aria-label="Close" @click="expanded=false"></button>
    <section class="chat-panel">
      <div class="bar">
        <button :aria-expanded="expanded" :title="t('Conversas','Conversations')"
          @click="expanded=!expanded"><PanelLeft/></button>
        <button v-if="!expanded" title="Elden Guide" @click="move(-1)"><ArrowLeft/></button>
        <span>{{ current?.title || 'Melina' }}</span>
        <button :disabled="busy" :title="t('Atualizar','Refresh')"
          @click="run(()=>refresh())"><RefreshCw/></button>
        <template v-if="current">
          <button :disabled="busy" :title="t('Renomear','Rename')"
            @click="title=current.title;mode='rename'"><Pencil/></button>
          <button :disabled="busy||calling" :title="t('Excluir','Delete')"
            @click="mode='delete'"><Trash2/></button>
        </template>
      </div>
      <form class="edit" v-if="mode!=='read'" @submit.prevent="save">
        <input v-if="mode==='rename'" v-model="title" maxlength="120"
          :aria-label="t('Título','Title')" required />
        <span
          v-else>{{t('Excluir esta conversa do dispositivo? Cópias no provedor permanecem.','Delete this conversation from this device? Provider copies remain.')}}</span>
        <button
          :disabled="busy||(mode==='rename'&&!title.trim())"><Check/>{{ mode === 'delete' ? t('Excluir', 'Delete') : t('Salvar', 'Save') }}</button>
        <button type="button" :title="t('Cancelar','Cancel')" @click="mode='read'"><X/></button>
      </form>
      <div v-if="failed" class="edit"
        role="alert">{{ t('Histórico indisponível.', 'History unavailable.') }}<button @click="run(()=>refresh())">{{ t('Tentar novamente', 'Retry') }}</button></div>
      <div class="stream" ref="thread" @scroll.passive="trackScroll">
        <div v-if="messages.length" class="column turns">
          <template v-for="(line,i) in messages" :key="i">
            <div v-if="lines[i]&&lines[i-1]?.callId!==lines[i].callId"
              class="stamp">{{ date(lines[i].started) }} · {{ lines[i].provider === 'codex' ? 'Codex' : 'Antigravity' }}</div>
            <div class="turn" :class="line.role">
              <img v-if="line.role==='assistant'" :src="portrait" alt="Melina" />
              <p><span class="sr-only">{{ line.role === 'assistant' ? 'Melina' : t('Você', 'You') }}</span>{{ line.text }}</p>
            </div>
          </template>
        </div>
        <div v-else class="welcome">
          <img :src="portrait" alt="" />
          <h1>Melina</h1>
          <p>{{busy?t('Carregando…','Loading…'):here?t('Aguardando a conversa…','Waiting for conversation…'):t('Sobre o que vamos conversar?','What shall we talk about?')}}</p>
        </div>
      </div>
      <div class="column dock">
        <p role="alert" v-if="alert">{{ alert }}</p>
        <button v-if="calling&&!here" class="action" :disabled="busy"
          @click="choose('')"><AudioLines/>{{ t('Voltar à chamada', 'Return to call') }}</button>
        <form v-else-if="typing" @submit.prevent="send">
          <button type="button" :title="t('Ver chamada','View call')"
            @click="open"><AudioLines/></button>
          <input v-model="draft" :disabled="sending"
            :placeholder="t('Mensagem para Melina','Message Melina')"
            :aria-label="t('Mensagem para Melina','Message Melina')" />
          <button :disabled="sending||!draft.trim()" :title="t('Enviar','Send')"><ArrowUp/></button>
        </form>
        <div v-if="!calling" class="styles" role="group"
          :aria-label="t('Modo de fala da Melina','Melina answer style')">
          <button v-for="item in styles" :key="item.id" :aria-pressed="style===item.id"
            :title="item.hint" @click="chooseStyle(item.id)">{{ item.label }}</button>
        </div>
        <button v-if="!typing&&!(calling&&!here)" class="action"
          @click="open"><AudioLines/>{{ calling ? t('Ver chamada', 'View call') : t('Abrir modo de voz', 'Open voice mode') }}</button>
        <small>{{calling?t('Chamada em andamento · A transcrição é salva ao encerrar.','Call in progress · Transcript saved on hangup.'):t('Cada chamada é uma conversa nova. A Melina consulta as anteriores só quando precisar.','Each call is a new conversation. Melina looks up earlier ones only when needed.')}}</small>
      </div>
    </section>
  </div>
</template>
<style scoped>
.chat {
  --accent: #e6cb93;
}
.threads,
.chat-panel,
.list,
.stream,
.welcome,
.dock {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
}
.threads {
  width: clamp(250px,23vw,310px);
  padding: 0 14px;
  background: #171816;
  border-right: 1px solid var(--line);
  gap: 12px;
}
.back {
  height: 62px;
  font: 20px var(--serif);
  padding: 0 10px;
}
.new-thread,
.find,
.local,
.bar,
.edit,
.dock form {
  display: flex;
  align-items: center;
  gap: 10px;
}
.new-thread,
.find {
  padding: 0 12px;
  height: 40px;
  border-radius: 10px;
}
.new-thread {
  background: #ddbd8015;
  border: 1px solid #ddbd8033;
  color: var(--accent);
}
.find {
  background: #0e0f0e;
  color: var(--muted);
}
input {
  flex: 1;
  min-width: 0;
  outline: none;
}
.find:focus-within,
.dock form:focus-within {
  box-shadow: 0 0 0 1px var(--gold);
}
.caption {
  font-size: 11px;
  letter-spacing: .12em;
  text-transform: uppercase;
  color: var(--gold);
  padding: 16px 10px 0;
}
.list,
.stream {
  position: relative;
  flex: 1;
  overflow: auto;
  overscroll-behavior-y: none;
}
.list {
  gap: 4px;
}
.list button {
  display: block;
  padding: 12px;
  flex: none;
  border-radius: 10px;
}
.list span,
.bar span {
  display: block;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.list button[aria-current=true] {
  background: #ffffff0e;
  color: var(--accent);
}
small,
.list p,
.stamp {
  color: var(--muted);
  font-size: 12px;
  line-height: 1.5;
}
.list small {
  display: block;
  margin-top: 5px;
}
.list p {
  padding: 10px;
}
.local {
  padding: 18px 8px;
  border-top: 1px solid var(--line);
}
.chat-panel {
  flex: 1;
  background: radial-gradient(ellipse at 50% 0,#ac8a4710,transparent 58%);
}
.bar,
.edit {
  padding: 12px 20px;
  border-bottom: 1px solid #ffffff12;
  gap: 4px;
}
.bar span {
  flex: 1;
  font-weight: 500;
  font-size: 16px;
  margin: 0 8px;
}
.bar button,
.edit button {
  padding: 10px;
  color: #cbc5b7;
}
.edit {
  justify-content: center;
  flex-wrap: wrap;
}
.edit input {
  border: 1px solid var(--gold);
  padding: 8px;
  border-radius: 6px;
  max-width: 460px;
}
.column {
  width: min(760px,92%);
  margin-inline: auto;
}
.turns {
  padding: 12px 0 25px;
}
.stamp {
  display: flex;
  align-items: center;
  gap: 14px;
  margin: 20px 0 30px;
}
.stamp:before,
.stamp:after {
  content: '';
  height: 1px;
  background: #ffffff14;
  flex: 1;
}
.turn {
  display: flex;
  align-items: flex-start;
  gap: 13px;
  margin-bottom: 26px;
  font-size: 16px;
  line-height: 1.65;
}
.turn p {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  min-width: 0;
}
.turn img,
.welcome img {
  object-fit: cover;
  object-position: 50% 15%;
  background: #383329;
  border-radius: 50%;
  border: 1px solid #bda57377;
}
.turn img {
  width: 36px;
  height: 36px;
  flex: none;
}
.assistant p {
  padding-top: 4px;
}
.user {
  justify-content: flex-end;
}
.user p {
  padding: 11px 18px;
  background: #2c2b26;
  border-radius: 20px 20px 5px 20px;
  max-width: 82%;
}
.welcome {
  margin: auto;
  text-align: center;
  align-items: center;
  padding: 24px;
  min-height: max-content;
  color: var(--muted);
  font-size: 16px;
}
.welcome img {
  width: 112px;
  height: 112px;
  box-shadow: 0 0 85px #c29b5230;
}
.welcome h1 {
  font: 40px var(--serif);
  color: var(--accent);
  margin: 16px 0 2px;
}
.dock {
  padding: 14px 0 20px;
  align-items: center;
  gap: 12px;
  text-align: center;
}
.dock form {
  width: 100%;
  background: #242420;
  padding: 9px 10px 9px 20px;
  border-radius: 28px;
  border: 1px solid var(--line);
}
.dock form button,
.action {
  background: var(--accent);
  color: #241e15;
  border-radius: 30px;
  padding: 10px;
}
.action {
  font-weight: 600;
  padding: 14px 23px;
}
.styles {
  display: flex;
  gap: 4px;
  padding: 4px;
  border: 1px solid var(--line);
  border-radius: 30px;
}
.styles button {
  padding: 7px 16px;
  border-radius: 30px;
  color: var(--muted);
}
.styles button[aria-pressed=true] {
  background: #ddbd8026;
  color: var(--accent);
}
.dock .action:hover:not(:disabled),
.dock form button:hover:not(:disabled) {
  background: #f3dcac;
  color: #241e15;
}
.veil {
  display: none;
}
@media (max-width:740px) {
  .threads {
    position: absolute;
    inset: 0 auto 0 0;
    z-index: 3;
    width: min(300px,85vw);
  }
  .veil {
    display: block;
    position: absolute;
    inset: 0;
    background: #0009;
    z-index: 2;
  }
  .bar {
    padding: 7px;
  }
  .turn {
    font-size: 15px;
    gap: 8px;
  }
  .dock {
    padding-bottom: 12px;
  }
}
</style>
