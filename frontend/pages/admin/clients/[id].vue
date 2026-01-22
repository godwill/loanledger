<template>
  <div class="client-detail-page">
    <div v-if="loading">Loading...</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <div v-else-if="client">
      <div class="page-header">
        <h1>{{ client.full_name }}</h1>
        <div class="actions">
          <button @click="editClient" class="btn-primary">Edit Client</button>
          <button @click="printStatement" class="btn-secondary" disabled>Print Statement</button>
        </div>
      </div>

      <div class="client-info-section">
        <h2>Client Information</h2>
        <table class="info-table">
          <tr>
            <td>Full Name:</td>
            <td>{{ client.full_name }}</td>
          </tr>
          <tr>
            <td>Phone:</td>
            <td>{{ client.phone || '-' }}</td>
          </tr>
          <tr>
            <td>National ID:</td>
            <td>{{ client.national_id || '-' }}</td>
          </tr>
          <tr>
            <td>Employer:</td>
            <td>{{ client.employer || '-' }}</td>
          </tr>
          <tr>
            <td>Assigned Agent:</td>
            <td>{{ client.assigned_agent_name || client.assigned_agent_id }}</td>
          </tr>
          <tr v-if="client.notes">
            <td>Notes:</td>
            <td>{{ client.notes }}</td>
          </tr>
          <tr>
            <td>Created:</td>
            <td>{{ formatDate(client.created_at) }}</td>
          </tr>
        </table>
      </div>

      <div class="loans-section">
        <h2>Loans</h2>
        <p class="placeholder-text">Loan history will be displayed here</p>
        <!-- TODO: Add loans table when loans API is ready -->
      </div>
    </div>
  </div>
</template>

<script setup>
definePageMeta({
  middleware: 'auth',
  layout: 'admin'
})

const route = useRoute()
const { fetchClient, clients } = useClients()
const client = ref(null)
const loading = ref(true)
const error = ref(null)

onMounted(async () => {
  await loadClient()
})

const loadClient = async () => {
  try {
    loading.value = true
    error.value = null
    client.value = await fetchClient(route.params.id)
  } catch (err) {
    error.value = err.response?.data?.error || 'Failed to load client'
    console.error('Failed to load client:', err)
  } finally {
    loading.value = false
  }
}

const editClient = () => {
  navigateTo(`/admin/clients?edit=${route.params.id}`)
}

const printStatement = () => {
  // Placeholder - will be implemented when statement API is ready
  alert('Print statement feature coming soon')
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleDateString()
}
</script>

<style scoped>
.client-detail-page {
  background: white;
  border-radius: 4px;
  padding: 1.5rem;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #eee;
}

.page-header h1 {
  margin: 0;
  font-size: 1.75rem;
}

.actions {
  display: flex;
  gap: 0.5rem;
}

.btn-primary {
  background-color: #007bff;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
}

.btn-primary:hover {
  background-color: #0056b3;
}

.btn-secondary {
  background-color: #6c757d;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
}

.btn-secondary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.client-info-section,
.loans-section {
  margin-bottom: 2rem;
}

.client-info-section h2,
.loans-section h2 {
  margin-bottom: 1rem;
  font-size: 1.25rem;
  color: #333;
}

.info-table {
  width: 100%;
  border-collapse: collapse;
}

.info-table td {
  padding: 0.75rem;
  border-bottom: 1px solid #eee;
}

.info-table td:first-child {
  font-weight: 600;
  width: 150px;
  color: #666;
}

.placeholder-text {
  color: #666;
  font-style: italic;
  padding: 2rem;
  text-align: center;
}

.error {
  color: #dc3545;
  padding: 2rem;
  text-align: center;
}
</style>
