<template>
  <div
    class="relative flex min-h-screen items-center justify-center overflow-hidden p-4"
    :class="{ 'auth-aurora': aurora }"
  >
    <!-- Background -->
    <div
      class="auth-background absolute inset-0 bg-gradient-to-br from-gray-50 via-primary-50/30 to-gray-100 dark:from-dark-950 dark:via-dark-900 dark:to-dark-950"
    ></div>

    <!-- Decorative Elements -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <!-- Gradient Orbs -->
      <div
        class="auth-orb absolute -right-40 -top-40 h-80 w-80 rounded-full bg-primary-400/20 blur-3xl"
      ></div>
      <div
        class="auth-orb absolute -bottom-40 -left-40 h-80 w-80 rounded-full bg-primary-500/15 blur-3xl"
      ></div>
      <div
        class="auth-orb absolute left-1/2 top-1/2 h-96 w-96 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary-300/10 blur-3xl"
      ></div>

      <!-- Grid Pattern -->
      <div
        class="auth-grid absolute inset-0 bg-[linear-gradient(rgba(20,184,166,0.03)_1px,transparent_1px),linear-gradient(90deg,rgba(20,184,166,0.03)_1px,transparent_1px)] bg-[size:64px_64px]"
      ></div>
    </div>

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-md">
      <!-- Logo/Brand -->
      <div class="mb-8 text-center">
        <!-- Custom Logo or Default Logo -->
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl shadow-lg shadow-primary-500/30"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="text-gradient mb-2 text-3xl font-bold">
            {{ siteName }}
          </h1>
          <p class="text-sm text-gray-500 dark:text-dark-400">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div class="card-glass rounded-2xl p-8 shadow-glass">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-8 text-center text-xs text-gray-400 dark:text-dark-500">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const { aurora = false } = defineProps<{ aurora?: boolean }>()

const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-aurora {
  --auth-ink: #19162b;
  --auth-muted: #68627b;
  background: #f7f7fc;
}

.auth-aurora .auth-background {
  background:
    radial-gradient(ellipse 55% 48% at 8% 0%, rgba(190, 170, 255, 0.38), transparent 70%),
    radial-gradient(ellipse 50% 45% at 98% 2%, rgba(111, 218, 239, 0.28), transparent 72%),
    radial-gradient(ellipse 45% 38% at 52% 42%, rgba(244, 157, 207, 0.13), transparent 72%);
}

.auth-aurora :deep(.text-gray-900) { color: var(--auth-ink); }
.auth-aurora :deep(.text-gray-500) { color: var(--auth-muted); }
.auth-aurora :deep(.text-gray-400) { color: #9a91a4; }
.auth-aurora :deep(.text-primary-600),
.auth-aurora :deep(.text-primary-500),
.auth-aurora :deep(.text-primary-400) { color: #6d49df; }
.auth-aurora :deep(.text-primary-600:hover),
.auth-aurora :deep(.text-primary-500:hover) { color: #7957e8; }

.auth-aurora .auth-orb {
  background-color: transparent;
}

.auth-aurora .auth-grid {
  background-image:
    linear-gradient(rgba(83, 70, 125, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(83, 70, 125, 0.035) 1px, transparent 1px);
}

.dark .auth-aurora :deep(.btn-secondary) {
  color: #f1edff;
  border-color: rgba(196, 181, 253, 0.25);
  background: #28203d;
}

.dark .auth-aurora :deep(.btn-secondary:hover:not(:disabled)) {
  background: #35294e;
}

.auth-aurora .text-gradient {
  background-image: linear-gradient(105deg, #6f4de1, #9a63dc 48%, #35a6c9);
}

.auth-aurora .card-glass {
  border-color: rgba(255, 255, 255, 0.92);
  background: rgba(255, 255, 255, 0.68);
  box-shadow: 0 24px 70px -34px rgba(62, 48, 112, 0.25), inset 0 1px 0 #fff;
  backdrop-filter: blur(20px) saturate(150%);
}

.auth-aurora :deep(.input) {
  background: rgba(255, 255, 255, 0.72);
  color: #19162b;
}

.auth-aurora :deep(.input:not(.input-error, .border-red-500, .border-green-500):focus) {
  border-color: #8b5cf6;
  --tw-ring-color: rgba(139, 92, 246, 0.3);
}

.auth-aurora :deep(.btn-primary) {
  background: linear-gradient(135deg, #7655ef, #8a5cf4 48%, #568fe8);
  box-shadow: 0 12px 26px -12px rgba(113, 81, 226, 0.72);
}

.auth-aurora :deep(.btn-primary:hover:not(:disabled)) {
  background: linear-gradient(135deg, #6543d6, #7952df 48%, #467fd2);
}

.auth-aurora :deep(.btn-secondary) {
  border-color: rgba(105, 91, 145, 0.16);
  background: rgba(255, 255, 255, 0.68);
  color: #37324b;
}

.auth-aurora :deep(.btn-secondary:hover:not(:disabled)) {
  border-color: rgba(121, 87, 232, 0.28);
  background: #fff;
}

.auth-aurora :deep(.bg-gray-200) { background-color: rgba(105, 91, 145, 0.14); }

.dark .auth-aurora {
  --auth-ink: #f1edff;
  --auth-muted: #b8aecb;
  background: #171426;
}

.dark .auth-aurora .auth-background {
  background:
    radial-gradient(ellipse 55% 48% at 8% 0%, rgba(121, 87, 232, 0.23), transparent 70%),
    radial-gradient(ellipse 50% 45% at 98% 2%, rgba(47, 167, 201, 0.17), transparent 72%),
    radial-gradient(ellipse 45% 38% at 52% 42%, rgba(196, 98, 169, 0.1), transparent 72%);
}

.dark .auth-aurora .card-glass {
  border-color: rgba(255, 255, 255, 0.1);
  background: rgba(23, 20, 38, 0.72);
  box-shadow: 0 24px 70px -34px rgba(0, 0, 0, 0.52), inset 0 1px 0 rgba(255, 255, 255, 0.08);
}

.dark .auth-aurora :deep(.input) {
  background: rgba(23, 20, 38, 0.72);
  color: #f1edff;
}

.dark .auth-aurora :deep(.text-primary-600),
.dark .auth-aurora :deep(.text-primary-500),
.dark .auth-aurora :deep(.text-primary-400) { color: #c4b5fd; }

.text-gradient {
  @apply bg-gradient-to-r from-primary-600 to-primary-500 bg-clip-text text-transparent;
}
</style>
