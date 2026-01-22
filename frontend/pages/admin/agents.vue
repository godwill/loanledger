<template>
  <div class="agents-page">
    <div class="page-header">
      <div class="controls-top">
        <div class="search-filters">
          <input
            v-model="searchQuery"
            @input="debouncedSearch"
            type="text"
            placeholder="Search by name or email..."
            class="search-input"
          />
          <select v-model="roleFilter" @change="loadUsers" class="filter-select">
            <option value="">All Roles</option>
            <option value="agent">Agent</option>
            <option value="manager">Manager</option>
            <option value="owner">Owner</option>
          </select>
        </div>
        <button @click="showModal = true; editingUser = null" class="btn-primary">
          Add Agent
        </button>
      </div>
    </div>

    <div v-if="loading" class="loading">Loading...</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <div v-else>
      <table class="data-table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Email</th>
            <th>Role</th>
            <th>Manager</th>
            <th>Status</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users" :key="user.id">
            <td>{{ user.name }}</td>
            <td>{{ user.email }}</td>
            <td>
              <span class="role-badge" :class="`role-${user.role}`">
                {{ user.role }}
              </span>
            </td>
            <td>{{ getManagerName(user.manager_id) }}</td>
            <td>
              <span :class="user.active ? 'status-active' : 'status-inactive'">
                {{ user.active ? 'Active' : 'Inactive' }}
              </span>
            </td>
            <td>{{ formatDate(user.created_at) }}</td>
            <td>
              <button @click="editUser(user)" class="btn-link">Edit</button>
            </td>
          </tr>
          <tr v-if="users.length === 0">
            <td colspan="7" class="empty-state">No users found</td>
          </tr>
        </tbody>
      </table>
    </div>

    <UserFormModal
      v-if="showModal"
      :user="editingUser"
      :managers="managers"
      @close="showModal = false"
      @saved="handleSaved"
    />
  </div>
</template>

<script setup>
definePageMeta({
  middleware: ['auth', 'admin-agents'],
  layout: 'admin'
})

const { fetchUsers, fetchManagers, createUser, updateUser, users, loading, error } = useUsers()
const searchQuery = ref('')
const roleFilter = ref('')
const showModal = ref(false)
const editingUser = ref(null)
const managers = ref([])

let searchTimeout = null

const debouncedSearch = () => {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    loadUsers()
  }, 300)
}

onMounted(async () => {
  await loadUsers()
  await loadManagersList()
})

const loadUsers = async () => {
  try {
    await fetchUsers({
      q: searchQuery.value || undefined,
      role: roleFilter.value || undefined
    })
  } catch (err) {
    console.error('Failed to load users:', err)
  }
}

const loadManagersList = async () => {
  try {
    managers.value = await fetchManagers()
  } catch (err) {
    console.error('Failed to load managers:', err)
  }
}

const editUser = (user) => {
  editingUser.value = user
  showModal.value = true
}

const handleSaved = () => {
  showModal.value = false
  editingUser.value = null
  loadUsers()
}

const getManagerName = (managerId) => {
  if (!managerId) return '-'
  const manager = managers.value.find(m => m.id === managerId)
  return manager ? manager.name : managerId
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleDateString()
}
</script>

<style scoped>
.agents-page {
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

.role-badge {
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 500;
  text-transform: capitalize;
}

.role-owner {
  background-color: #ffc107;
  color: #000;
}

.role-manager {
  background-color: #17a2b8;
  color: white;
}

.role-agent {
  background-color: #28a745;
  color: white;
}

.status-active {
  color: #28a745;
  font-weight: 500;
}

.status-inactive {
  color: #dc3545;
  font-weight: 500;
}

.btn-link {
  background: none;
  border: none;
  color: #007bff;
  cursor: pointer;
  text-decoration: underline;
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
