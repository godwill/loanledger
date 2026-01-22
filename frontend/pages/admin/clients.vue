<template>
  <div class="clients-page">
    <div class="page-header">
      <div class="controls-top">
        <div class="search-filters">
          <input
            v-model="searchQuery"
            @input="debouncedSearch"
            type="text"
            placeholder="Search by name or phone..."
            class="search-input"
          />
          <select v-model="agentFilter" @change="loadClients" class="filter-select">
            <option value="">All Agents</option>
            <option v-for="agent in assignableAgents" :key="agent.id" :value="agent.id">
              {{ agent.name }}
            </option>
          </select>
        </div>
        <button @click="showModal = true; editingClient = null" class="btn-primary">
          Add Client
        </button>
      </div>
    </div>

    <div v-if="loading" class="loading">Loading...</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <div v-else>
      <table class="data-table">
        <thead>
          <tr>
            <th>Full Name</th>
            <th>Phone</th>
            <th>Agent</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="client in clients" :key="client?.id || Math.random()">
            <td>{{ client?.full_name || '-' }}</td>
            <td>{{ client?.phone || '-' }}</td>
            <td>{{ client?.assigned_agent_name || '-' }}</td>
            <td>{{ client?.created_at ? formatDate(client.created_at) : '-' }}</td>
            <td>
              <button v-if="client?.id" @click="viewClient(client.id)" class="btn-link">View</button>
              <button v-if="client?.id" @click="editClient(client)" class="btn-link">Edit</button>
            </td>
          </tr>
          <tr v-if="!clients || clients.length === 0">
            <td colspan="5" class="empty-state">No clients found</td>
          </tr>
        </tbody>
      </table>
    </div>

    <ClientFormModal
      v-if="showModal"
      :client="editingClient"
      :assignable-agents="assignableAgents"
      @close="showModal = false"
      @saved="handleSaved"
    />
  </div>
</template>

<script setup>
definePageMeta({
  middleware: 'auth',
  layout: 'admin'
})

const { fetchClients, clients, loading, error } = useClients()
const { fetchAgents, agents: assignableAgents } = useAssignableAgents()
const searchQuery = ref('')
const agentFilter = ref('')
const showModal = ref(false)
const editingClient = ref(null)

let searchTimeout = null

const debouncedSearch = () => {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    loadClients()
  }, 300)
}

onMounted(async () => {
  await loadAssignableAgents()
  await loadClients()
  
  // Check if we need to open edit modal from query param
  const route = useRoute()
  if (route.query.edit && clients.value && clients.value.length > 0) {
    const client = clients.value.find(c => c && c.id === route.query.edit)
    if (client) {
      editClient(client)
    }
  }
})

const loadAssignableAgents = async () => {
  try {
    await fetchAgents()
  } catch (err) {
    console.error('Failed to load assignable agents:', err)
  }
}

const loadClients = async () => {
  try {
    await fetchClients({
      q: searchQuery.value || undefined,
      agent_id: agentFilter.value || undefined
    })
  } catch (err) {
    console.error('Failed to load clients:', err)
  }
}

const editClient = (client) => {
  if (!client || !client.id) {
    console.error('Invalid client object:', client)
    return
  }
  editingClient.value = client
  showModal.value = true
}

const viewClient = (id) => {
  if (!id) {
    console.error('Invalid client ID:', id)
    return
  }
  navigateTo(`/admin/clients/${id}`)
}

const handleSaved = () => {
  showModal.value = false
  editingClient.value = null
  loadClients()
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleDateString()
}
</script>

<style scoped>
.clients-page {
  background: white;
  border-radius: 4px;
  padding: 1.5rem;
}

.page-header {
  margin-bottom: 1.5rem;
}

.controls-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
}

.search-filters {
  display: flex;
  gap: 1rem;
  flex: 1;
}

.search-input {
  flex: 1;
  max-width: 400px;
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
}

.filter-select {
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
}

.btn-primary {
  background-color: #007bff;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  white-space: nowrap;
}

.btn-primary:hover {
  background-color: #0056b3;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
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
  color: #333;
}

.btn-link {
  background: none;
  border: none;
  color: #007bff;
  cursor: pointer;
  text-decoration: underline;
  margin-right: 0.5rem;
}

.btn-link:hover {
  color: #0056b3;
}

.empty-state {
  text-align: center;
  padding: 2rem;
  color: #666;
}

.loading,
.error {
  padding: 2rem;
  text-align: center;
}

.error {
  color: #dc3545;
}
</style>
