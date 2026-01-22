<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2>{{ user ? 'Edit User' : 'Add Agent' }}</h2>
        <button @click="$emit('close')" class="close-btn">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-group">
          <label>Name *</label>
          <input v-model="form.name" required />
        </div>

        <div class="form-group">
          <label>Email *</label>
          <input v-model="form.email" type="email" required />
        </div>

        <div class="form-group">
          <label>Password {{ user ? '(leave blank to keep current)' : '*' }}</label>
          <input v-model="form.password" type="password" :required="!user" />
        </div>

        <div class="form-group">
          <label>Role *</label>
          <select v-model="form.role" required @change="onRoleChange">
            <option value="agent">Agent</option>
            <option value="manager">Manager</option>
            <option v-if="canCreateOwner" value="owner">Owner</option>
          </select>
        </div>

        <div v-if="form.role === 'agent'" class="form-group">
          <label>Manager *</label>
          <select v-model="form.manager_id" required>
            <option value="">Select Manager</option>
            <option v-for="manager in managers" :key="manager.id" :value="manager.id">
              {{ manager.name }}
            </option>
          </select>
        </div>

        <div v-if="canEditActive" class="form-group">
          <label>
            <input v-model="form.active" type="checkbox" />
            Active
          </label>
        </div>

        <div v-if="submitError" class="error-message">
          {{ submitError }}
        </div>

        <div class="modal-footer">
          <button type="button" @click="$emit('close')" class="btn-secondary">
            Cancel
          </button>
          <button type="submit" :disabled="submitting" class="btn-primary">
            {{ submitting ? 'Saving...' : 'Save' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  user: {
    type: Object,
    default: null
  },
  managers: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'saved'])

const { createUser, updateUser } = useUsers()
const currentUser = ref(null)
const submitting = ref(false)
const submitError = ref('')

const form = ref({
  name: '',
  email: '',
  password: '',
  role: 'agent',
  manager_id: '',
  active: true
})

const canCreateOwner = ref(false)
const canEditActive = ref(false)

onMounted(() => {
  const userStr = localStorage.getItem('user')
  if (userStr) {
    currentUser.value = JSON.parse(userStr)
    canCreateOwner.value = currentUser.value?.role === 'owner'
    canEditActive.value = currentUser.value?.role === 'owner' || currentUser.value?.role === 'manager'
  }

  if (props.user) {
    form.value = {
      name: props.user.name,
      email: props.user.email,
      password: '',
      role: props.user.role,
      manager_id: props.user.manager_id || '',
      active: props.user.active
    }
  } else {
    // If current user is manager, auto-assign to themselves
    if (currentUser.value?.role === 'manager') {
      form.value.manager_id = currentUser.value.id
    }
  }
})

const onRoleChange = () => {
  if (form.value.role !== 'agent') {
    form.value.manager_id = ''
  } else if (currentUser.value?.role === 'manager') {
    form.value.manager_id = currentUser.value.id
  }
}

const handleSubmit = async () => {
  submitting.value = true
  submitError.value = ''

  try {
    const data = {
      name: form.value.name,
      email: form.value.email,
      role: form.value.role,
      manager_id: form.value.role === 'agent' ? form.value.manager_id : null,
      active: form.value.active
    }

    if (form.value.password) {
      data.password = form.value.password
    }

    if (props.user) {
      await updateUser(props.user.id, data)
      showToast('User updated successfully')
    } else {
      if (!data.password) {
        submitError.value = 'Password is required for new users'
        submitting.value = false
        return
      }
      await createUser(data)
      showToast('User created successfully')
    }

    emit('saved')
  } catch (err) {
    submitError.value = err.response?.data?.error || 'Failed to save user'
  } finally {
    submitting.value = false
  }
}

const showToast = (message) => {
  // Simple toast notification
  const toast = document.createElement('div')
  toast.textContent = message
  toast.style.cssText = `
    position: fixed;
    top: 20px;
    right: 20px;
    background: #28a745;
    color: white;
    padding: 1rem 1.5rem;
    border-radius: 4px;
    z-index: 10000;
    box-shadow: 0 2px 8px rgba(0,0,0,0.2);
  `
  document.body.appendChild(toast)
  setTimeout(() => {
    document.body.removeChild(toast)
  }, 3000)
}
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 4px;
  width: 90%;
  max-width: 500px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #eee;
}

.modal-header h2 {
  margin: 0;
  font-size: 1.25rem;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #666;
  padding: 0;
  width: 2rem;
  height: 2rem;
  display: flex;
  align-items: center;
  justify-content: center;
}

.close-btn:hover {
  color: #000;
}

.modal-body {
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
  color: #333;
}

.form-group input[type="text"],
.form-group input[type="email"],
.form-group input[type="password"],
.form-group select {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 0.875rem;
}

.form-group input[type="checkbox"] {
  margin-right: 0.5rem;
}

.error-message {
  background-color: #f8d7da;
  color: #721c24;
  padding: 0.75rem;
  border-radius: 4px;
  margin-bottom: 1rem;
  font-size: 0.875rem;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 1.5rem;
  padding-top: 1.5rem;
  border-top: 1px solid #eee;
}

.btn-primary {
  background-color: #007bff;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.875rem;
}

.btn-primary:hover:not(:disabled) {
  background-color: #0056b3;
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-secondary {
  background-color: #6c757d;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.875rem;
}

.btn-secondary:hover {
  background-color: #5a6268;
}
</style>
