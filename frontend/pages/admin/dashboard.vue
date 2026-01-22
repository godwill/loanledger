<template>
  <div class="placeholder-page">
    <h1>Dashboard</h1>
    <p>Coming soon</p>
  </div>
</template>

<script setup>
definePageMeta({
  middleware: 'auth',
  layout: 'admin'
})
</script>

<style scoped>
.placeholder-page {
  background: white;
  padding: 2rem;
  border-radius: 4px;
  text-align: center;
}
</style>
