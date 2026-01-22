<template>
  <div class="clients-page">
    <div class="page-header">
      <h1>Clients</h1>
      <button @click="showCreateModal = true" class="btn-primary">Add Client</button>
    </div>

    <div class="search-bar">
      <input v-model="searchQuery" @input="loadClients" placeholder="Search by name, phone, or ID..." />
    </div>

    <div v-if="loading">Loading...</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Phone</th>
          <th>National ID</th>
          <th>Employer</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="client in clients" :key="client?.id || Math.random()">
          <td>{{ client?.full_name || '-' }}</td>
          <td>{{ client?.phone || '-' }}</td>
          <td>{{ client?.national_id || '-' }}</td>
          <td>{{ client?.employer || '-' }}</td>
          <td>
            <button v-if="client?.id" @click="viewClient(client.id)" class="btn-link">View</button>
          </td>
        </tr>
        <tr v-if="!clients || clients.length === 0">
          <td colspan="5" class="empty-state">No clients found</td>
        </tr>
      </tbody>
    </table>

    <!-- Create Client Modal -->
    <div v-if="showCreateModal" class="modal">
      <div class="modal-content">
        <h2>Add Client</h2>
        <form @submit.prevent="createClient">
          <div class="form-group">
            <label>Full Name *</label>
            <input v-model="newClient.full_name" required />
          </div>
          <div class="form-group">
            <label>Phone</label>
            <input v-model="newClient.phone" />
          </div>
          <div class="form-group">
            <label>National ID</label>
            <input v-model="newClient.national_id" />
          </div>
          <div class="form-group">
            <label>Employer</label>
            <input v-model="newClient.employer" />
          </div>
          <div class="form-group">
            <label>Assigned Agent *</label>
            <select
              v-model="newClient.assigned_agent_id"
              required
              :disabled="currentUser?.role === 'agent'"
              :class="{ 'disabled': currentUser?.role === 'agent' }"
            >
              <option value="">Select Agent</option>
              <option v-for="agent in assignableAgents" :key="agent.id" :value="agent.id">
                {{ agent.name }}
              </option>
            </select>
            <small v-if="currentUser?.role === 'agent'" class="help-text">
              Agents can only assign clients to themselves
            </small>
          </div>
          <div class="form-group">
            <label>Notes</label>
            <textarea v-model="newClient.notes"></textarea>
          </div>
          <div class="form-actions">
            <button type="button" @click="showCreateModal = false" class="btn-secondary">Cancel</button>
            <button type="submit" class="btn-primary">Create</button>
          </div>
        </form>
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
const clients = ref([])
const assignableAgents = ref([])
const loading = ref(true)
const searchQuery = ref('')
const showCreateModal = ref(false)
const currentUser = ref(null)
const newClient = ref({
  full_name: '',
  phone: '',
  national_id: '',
  employer: '',
  notes: '',
  assigned_agent_id: ''
})

onMounted(async () => {
  const userStr = localStorage.getItem('user')
  if (userStr) {
    currentUser.value = JSON.parse(userStr)
    // Agents can only assign to themselves
    if (currentUser.value.role === 'agent') {
      newClient.value.assigned_agent_id = currentUser.value.id
    }
  }
  await loadAssignableAgents()
  await loadClients()
})

const loadAssignableAgents = async () => {
  try {
    const response = await $api.get('/agents/assignable')
    assignableAgents.value = response.data || []
  } catch (err) {
    console.error('Failed to load assignable agents:', err)
    assignableAgents.value = []
  }
}

const loadClients = async () => {
  try {
    loading.value = true
    const params = searchQuery.value ? `?q=${encodeURIComponent(searchQuery.value)}` : ''
    const response = await $api.get(`/clients${params}`)
    // API now returns { items: [...] }
    const items = response.data?.items || response.data || []
    clients.value = Array.isArray(items) ? items.filter(item => item != null) : []
  } catch (err) {
    console.error('Failed to load clients:', err)
    clients.value = []
  } finally {
    loading.value = false
  }
}

const createClient = async () => {
  if (!newClient.value.assigned_agent_id) {
    alert('Please select an agent')
    return
  }
  
  try {
    await $api.post('/clients', newClient.value)
    showCreateModal.value = false
    // Reset form but preserve assigned_agent_id for agents
    const preservedAgentId = currentUser.value?.role === 'agent' ? newClient.value.assigned_agent_id : ''
    newClient.value = { 
      full_name: '', 
      phone: '', 
      national_id: '', 
      employer: '', 
      notes: '', 
      assigned_agent_id: preservedAgentId 
    }
    await loadClients()
  } catch (err) {
    const errorMsg = err.response?.data?.error || 'Failed to create client'
    if (errorMsg.includes('invalid agent') || errorMsg.includes('Invalid agent')) {
      alert('Please select a valid agent')
    } else if (errorMsg.includes('only assign')) {
      alert('You can only assign clients to agents under you')
    } else {
      alert(errorMsg)
    }
  }
}

const viewClient = (id) => {
  if (!id) {
    console.error('Invalid client ID:', id)
    return
  }
  navigateTo(`/clients/${id}`)
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.search-bar {
  margin-bottom: 1rem;
}

.search-bar input {
  width: 100%;
  max-width: 400px;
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

.empty-state {
  text-align: center;
  padding: 2rem;
  color: #666;
}

.btn-primary {
  background-color: #007bff;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
}

.btn-link {
  background: none;
  border: none;
  color: #007bff;
  cursor: pointer;
  text-decoration: underline;
}

.modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  padding: 2rem;
  border-radius: 4px;
  max-width: 500px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
}

.form-group select.disabled {
  background-color: #f5f5f5;
  cursor: not-allowed;
}

.help-text {
  display: block;
  margin-top: 0.25rem;
  font-size: 0.75rem;
  color: #666;
}

.form-actions {
  display: flex;
  gap: 1rem;
  justify-content: flex-end;
  margin-top: 1.5rem;
}

.btn-secondary {
  background-color: #6c757d;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
}
</style>
