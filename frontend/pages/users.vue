<template>
  <div class="users-page">
    <div class="page-header">
      <h1>User Management</h1>
      <button @click="showCreateModal = true" class="btn-primary">Add User</button>
    </div>

    <div v-if="loading">Loading...</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Email</th>
          <th>Role</th>
          <th>Manager</th>
          <th>Status</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="user in users" :key="user.id">
          <td>{{ user.name }}</td>
          <td>{{ user.email }}</td>
          <td>{{ user.role }}</td>
          <td>{{ getManagerName(user.manager_id) }}</td>
          <td>{{ user.active ? 'Active' : 'Inactive' }}</td>
          <td>
            <button @click="editUser(user)" class="btn-link">Edit</button>
            <button v-if="user.active" @click="deactivateUser(user.id)" class="btn-link">Deactivate</button>
            <button v-else @click="activateUser(user.id)" class="btn-link">Activate</button>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Create/Edit User Modal -->
    <div v-if="showCreateModal || editingUser" class="modal">
      <div class="modal-content">
        <h2>{{ editingUser ? 'Edit User' : 'Add User' }}</h2>
        <form @submit.prevent="saveUser">
          <div class="form-group">
            <label>Name *</label>
            <input v-model="userForm.name" required />
          </div>
          <div class="form-group">
            <label>Email *</label>
            <input v-model="userForm.email" type="email" required />
          </div>
          <div class="form-group">
            <label>Password {{ editingUser ? '(leave blank to keep current)' : '*' }}</label>
            <input v-model="userForm.password" type="password" :required="!editingUser" />
          </div>
          <div class="form-group">
            <label>Role *</label>
            <select v-model="userForm.role" required @change="onRoleChange">
              <option value="owner">Owner</option>
              <option value="manager">Manager</option>
              <option value="agent">Agent</option>
            </select>
          </div>
          <div v-if="userForm.role === 'agent'" class="form-group">
            <label>Manager *</label>
            <select v-model="userForm.manager_id" required>
              <option value="">Select Manager</option>
              <option v-for="manager in managers" :key="manager.id" :value="manager.id">
                {{ manager.name }}
              </option>
            </select>
          </div>
          <div class="form-actions">
            <button type="button" @click="closeModal" class="btn-secondary">Cancel</button>
            <button type="submit" class="btn-primary">Save</button>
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
const users = ref([])
const managers = ref([])
const loading = ref(true)
const showCreateModal = ref(false)
const editingUser = ref(null)
const userForm = ref({
  name: '',
  email: '',
  password: '',
  role: 'agent',
  manager_id: ''
})

onMounted(async () => {
  await loadUsers()
  await loadManagers()
})

const loadUsers = async () => {
  try {
    const response = await $api.get('/users')
    users.value = response.data
  } catch (err) {
    console.error('Failed to load users:', err)
  } finally {
    loading.value = false
  }
}

const loadManagers = async () => {
  try {
    const response = await $api.get('/users')
    managers.value = response.data.filter(u => u.role === 'manager' && u.active)
  } catch (err) {
    console.error('Failed to load managers:', err)
  }
}

const onRoleChange = () => {
  if (userForm.value.role !== 'agent') {
    userForm.value.manager_id = ''
  }
}

const editUser = (user) => {
  editingUser.value = user
  userForm.value = {
    name: user.name,
    email: user.email,
    password: '',
    role: user.role,
    manager_id: user.manager_id || ''
  }
  showCreateModal.value = true
}

const saveUser = async () => {
  try {
    const data = { ...userForm.value }
    if (editingUser.value && !data.password) {
      delete data.password
    }
    
    if (editingUser.value) {
      await $api.put(`/users/${editingUser.value.id}`, data)
    } else {
      await $api.post('/users', data)
    }
    
    closeModal()
    await loadUsers()
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to save user')
  }
}

const activateUser = async (id) => {
  try {
    await $api.post(`/users/${id}/activate`)
    await loadUsers()
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to activate user')
  }
}

const deactivateUser = async (id) => {
  try {
    await $api.post(`/users/${id}/deactivate`)
    await loadUsers()
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to deactivate user')
  }
}

const closeModal = () => {
  showCreateModal.value = false
  editingUser.value = null
  userForm.value = { name: '', email: '', password: '', role: 'agent', manager_id: '' }
}

const getManagerName = (managerId) => {
  if (!managerId) return '-'
  const manager = users.value.find(u => u.id === managerId)
  return manager ? manager.name : managerId
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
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
  margin-right: 0.5rem;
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
.form-group select {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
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
