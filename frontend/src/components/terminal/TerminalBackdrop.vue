<script setup lang="ts">
// What is seen behind the terminals: the picture of the theme (or the effect of the window), covered by the
// background of the theme so that the text stays readable.
import { useAppearance } from '../../composables/useAppearance'

const { current, picture, seeThrough } = useAppearance()
</script>

<template>
  <div v-if="seeThrough" class="backdrop" aria-hidden="true">
    <!-- Blurring makes the edges fade; the picture reaches over them. -->
    <div v-if="picture" class="picture" :style="{ backgroundImage: `url(${picture})`, inset: `${-2 * current.blur}px`, filter: current.blur ? `blur(${current.blur}px)` : undefined }" />
    <div class="cover" :style="{ opacity: current.cover / 100 }" />
  </div>
</template>

<style scoped>
.backdrop { position: absolute; inset: 0; overflow: hidden; pointer-events: none; }
.picture { position: absolute; background-position: center; background-size: cover; }
.cover { position: absolute; inset: 0; background: var(--term-bg); }
</style>
