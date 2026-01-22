<template>
  <div class="dashboard">
    <h1>Dashboard</h1>
    <div v-if="loading">Loading...</div>
    <div v-else class="stats-grid">
      <div class="stat-card">
        <h3>Active Loans</h3>
        <p class="stat-value">{{ stats.active_loans_count }}</p>
      </div>
      <div class="stat-card">
        <h3>Total Outstanding</h3>
        <p class="stat-value">{{ formatCurrency(stats.total_outstanding) }}</p>
      </div>
      <div class="stat-card">
        <h3>Overdue Loans</h3>
        <p class="stat-value">{{ stats.overdue_loans_count }}</p>
      </div>
      <div class="stat-card">
        <h3>Overdue Amount</h3>
        <p class="stat-value">{{ formatCurrency(stats.overdue_amount) }}</p>
      </div>
      <div class="stat-card">
        <h3>Payments Today</h3>
        <p class="stat-value">{{ formatCurrency(stats.payments_today) }}</p>
      </div>
      <div class="stat-card">
        <h3>Payments (30 days)</h3>
        <p class="stat-value">{{ formatCurrency(stats.payments_this_period) }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
definePageMeta({
  middleware: 'auth',
  layout: 'default'
})

const { $api } = useNuxtApp()
const stats = ref({
  active_loans_count: 0,
  total_outstanding: 0,
  overdue_loans_count: 0,
  overdue_amount: 0,
  payments_today: 0,
  payments_this_period: 0
})
const loading = ref(true)

onMounted(async () => {
  try {
    const response = await $api.get('/dashboard')
    stats.value = response.data
  } catch (err) {
    console.error('Failed to load dashboard:', err)
  } finally {
    loading.value = false
  }
})

const formatCurrency = (amount) => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'BWP'
  }).format(amount)
}
</script>

<style scoped>
.dashboard h1 {
  margin-bottom: 2rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.stat-card {
  background: white;
  padding: 1.5rem;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.stat-card h3 {
  font-size: 14px;
  color: #666;
  margin-bottom: 0.5rem;
  font-weight: normal;
}

.stat-value {
  font-size: 2rem;
  font-weight: bold;
  color: #333;
}
</style>
