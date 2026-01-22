<template>
  <div class="payments-page">
    <h1>Payments</h1>
    <div v-if="loading">Loading...</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>Date</th>
          <th>Amount</th>
          <th>Method</th>
          <th>Loan ID</th>
          <th>Reference</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="payment in payments" :key="payment.id">
          <td>{{ formatDate(payment.paid_at) }}</td>
          <td>{{ formatCurrency(payment.amount) }}</td>
          <td>{{ payment.method }}</td>
          <td>{{ payment.loan_id }}</td>
          <td>{{ payment.reference || '-' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
definePageMeta({
  middleware: 'auth',
  layout: 'default'
})

const { $api } = useNuxtApp()
const payments = ref([])
const loading = ref(true)

onMounted(async () => {
  await loadPayments()
})

const loadPayments = async () => {
  try {
    const response = await $api.get('/payments')
    payments.value = response.data
  } catch (err) {
    console.error('Failed to load payments:', err)
  } finally {
    loading.value = false
  }
}

const formatCurrency = (amount) => {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'BWP' }).format(amount)
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleDateString()
}
</script>

<style scoped>
.data-table {
  width: 100%;
  background: white;
  border-collapse: collapse;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.data-table th,
.data-table td {
  padding: 0.75rem;
  text-align: left;
  border-bottom: 1px solid #eee;
}

.data-table th {
  background-color: #f8f9fa;
  font-weight: 600;
}
</style>
