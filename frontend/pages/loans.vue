<template>
  <div class="loans-page">
    <h1>Loans</h1>
    
    <div class="filters">
      <select v-model="statusFilter" @change="loadLoans">
        <option value="">All Statuses</option>
        <option value="active">Active</option>
        <option value="overdue">Overdue</option>
        <option value="settled">Settled</option>
        <option value="written_off">Written Off</option>
      </select>
    </div>

    <div v-if="loading">Loading...</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>Client</th>
          <th>Principal</th>
          <th>Total Due</th>
          <th>Balance</th>
          <th>Status</th>
          <th>Start Date</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="loan in loans" :key="loan.id">
          <td>{{ getClientName(loan.client_id) }}</td>
          <td>{{ formatCurrency(loan.principal_amount) }}</td>
          <td>{{ formatCurrency(loan.total_due) }}</td>
          <td>{{ formatCurrency(loan.balance) }}</td>
          <td>{{ loan.status }}</td>
          <td>{{ formatDate(loan.start_date) }}</td>
          <td>
            <button @click="viewLoan(loan.id)" class="btn-link">View</button>
          </td>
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
const loans = ref([])
const clients = ref({})
const loading = ref(true)
const statusFilter = ref('')

onMounted(async () => {
  await loadLoans()
  await loadClients()
})

const loadLoans = async () => {
  try {
    loading.value = true
    const params = statusFilter.value ? `?status=${statusFilter.value}` : ''
    const response = await $api.get(`/loans${params}`)
    loans.value = response.data
  } catch (err) {
    console.error('Failed to load loans:', err)
  } finally {
    loading.value = false
  }
}

const loadClients = async () => {
  try {
    const response = await $api.get('/clients')
    response.data.forEach(c => {
      clients.value[c.id] = c.full_name
    })
  } catch (err) {
    console.error('Failed to load clients:', err)
  }
}

const getClientName = (id) => {
  return clients.value[id] || id
}

const viewLoan = (id) => {
  navigateTo(`/loans/${id}`)
}

const formatCurrency = (amount) => {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'BWP' }).format(amount)
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleDateString()
}
</script>

<style scoped>
.filters {
  margin-bottom: 1rem;
}

.filters select {
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
}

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

.btn-link {
  background: none;
  border: none;
  color: #007bff;
  cursor: pointer;
  text-decoration: underline;
}
</style>
