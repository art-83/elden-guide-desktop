<script setup lang="ts">
import { assistantWindow } from '../services/bridge'
import MelinaPanel from '../components/MelinaPanel.vue'
import Wiki from '../pages/Wiki.vue'
</script>
<template>
  <MelinaPanel v-if="assistantWindow" />
  <Wiki v-else />
</template>
