<script setup lang="ts">
useHead({
  meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
  title: 'AES Admin'
})
</script>

<template>
  <UApp>
    <NuxtLayout name="admin">
      <NuxtPage />
    </NuxtLayout>
  </UApp>
</template>
