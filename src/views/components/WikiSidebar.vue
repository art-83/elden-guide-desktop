<script setup lang="ts">
import { useWiki } from '../composables/shared/useWiki'
import {
  ChevronRight,
  Database,
  FileText,
  Folder,
  House,
  Map as MapIcon,
  MessagesSquare,
  Settings2,
  Star,
  UserRound,
} from '@lucide/vue'
import { icon } from '../utils/categoryArt'
const {
  go,
  open,
  t,
  isHome,

  current,
  favorites,
  stars,
  tree,
  rows,
  page,
  expanded,
  toggle,
  build,
} = useWiki()
</script>
<template>
  <aside class="rail">
    <button class="brand" @click="go({})">
    <img src="../../../static/icons/icon.png" alt="" /> Elden Guide
  </button>
    <nav>
      <button :class="{ active: isHome }"
        @click="go({})"><House />Wiki</button>
      <button :class="{active:current.profile}"
        @click="!current.profile && go({profile:true})"><UserRound/>{{ t('Meu Perfil', 'My Profile') }}</button>
      <button v-if="!build || tree.pages.has(20769)" :class="{active:current.id===20769}"
        @click="open(20769)"><MapIcon/>{{ t('Mapa interativo', 'Interactive map') }}</button>
      <button :class="{ active: current.favorites }" @click="go({ favorites: true })">
      <Star />{{ favorites }}<small v-if="stars.size">{{ stars.size }}</small>
    </button>
      <button :class="{ active: current.library }"
        @click="!current.library && go({ library: true })">
        <Database />{{ t('Gerenciar wikis', 'Manage wikis') }}
      </button>
      <button :class="{ active: current.setup }"
        @click="!current.setup && go({ setup: true })">
        <Settings2 />{{ t('Configuração inicial', 'Initial setup') }}
      </button>
      <button class="history-open" @click="go({melina:true})"><MessagesSquare/>Melina</button>
    </nav>
    <div v-if="build" class="label">{{ t('Enciclopédia', 'Encyclopedia') }}</div>
    <div class="tree">
      <div
        v-for="{ node, item, depth } in rows"
        :key="node?.path ?? item?.id"
        :style="{ paddingLeft: depth * 14 + 'px' }"
        :class="{ active: node ? current.folder === node.path : page?.id === item?.id }"
      >
        <template v-if="node">
          <button
            class="twist"
            :aria-expanded="expanded.has(node.path)"
            :aria-label="node.title"
            @click="toggle(node.path)"
          >
            <ChevronRight />
          </button>
          <button :title="node.title" @click="go({ folder: node.path })">
          <img v-if="!depth && icon(node)" :src="icon(node)" alt="" /><Folder v-else /><span>{{ node.title }}</span>
        </button>
        </template>
        <button v-else-if="item" class="leaf" :title="item.title" @click="open(item.id)">
        <FileText /><span>{{ item.title }}</span>
      </button>
      </div>
    </div>
    <div class="status" :class="{offline:!build}">
    <i></i
    >{{ build ? t('Wiki local', 'Local wiki') : t('Acervo não carregado', 'Library not loaded') }}
  </div>
  </aside>
</template>
