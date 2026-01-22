<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <div class="modal-header">
        <h2>{{ client ? 'Edit Client' : 'Add Client' }}</h2>
        <button @click="$emit('close')" class="close-btn">&times;</button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-group">
          <label>Full Name *</label>
          <input v-model="form.full_name" required />
        </div>

        <div class="form-group">
          <label>Phone</label>
          <input v-model="form.phone" type="tel" />
        </div>

        <div class="form-group">
          <label>National ID</label>
          <input v-model="form.national_id" />
        </div>

        <div class="form-group">
          <label>Employer</label>
          <input v-model="form.employer" />
        </div>

        <div class="form-group">
          <label>Assigned Agent *</label>
          <select
            v-model="form.assigned_agent_id"
            required
            :disabled="isAgentUser"
            :class="{ 'disabled': isAgentUser }"
          >
            <option value="">Select Agent</option>
            <option v-for="agent in assignableAgents" :key="agent.id" :value="agent.id">
              {{ agent.name }}
            </option>
          </select>
          <small v-if="isAgentUser" class="help-text">
            Agents can only assign clients to themselves
          </small>
        </div>

        <div class="form-group">
          <label>Notes</label>
          <textarea v-model="form.notes" rows="3"></textarea>
        </div>

        <div v-if="submitError" class="error-message">
          {{ submitError }}
        </div>

        <div class="modal-footer">
          <button type="button" @click="$emit('close')" class="btn-secondary">
            Cancel
          </button>
          <button type="submit" :disabled="submitting || !isFormValid" class="btn-primary">
            {{ submitting ? 'Saving...' : 'Save' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  client: {
    type: Object,
    default: null
  },
  assignableAgents: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'saved'])

const { createClient, updateClient } = useClients()
const currentUser = ref(null)
const submitting = ref(false)
const submitError = ref('')

const form = ref({
  full_name: '',
  phone: '',
  national_id: '',
  employer: '',
  notes: '',
  assigned_agent_id: ''
})

const isAgentUser = ref(false)

onMounted(() => {
  if (process.client) {
    const userStr = localStorage.getItem('user')
    if (userStr) {
      currentUser.value = JSON.parse(userStr)
      isAgentUser.value = currentUser.value?.role === 'agent'
      
      // If agent, auto-assign to self
      if (isAgentUser.value) {
        form.value.assigned_agent_id = currentUser.value.id
      }
    }
  }

  if (props.client) {
    form.value = {
      full_name: props.client.full_name,
      phone: props.client.phone || '',
      national_id: props.client.national_id || '',
      employer: props.client.employer || '',
      notes: props.client.notes || '',
      assigned_agent_id: props.client.assigned_agent_id
    }
  }
})

const isFormValid = computed(() => {
  return form.value.full_name.trim() !== '' && form.value.assigned_agent_id !== ''
})

const handleSubmit = async () => {
  submitting.value = true
  submitError.value = ''

  try {
    const data = {
      full_name: form.value.full_name.trim(),
      phone: form.value.phone?.trim() || null,
      national_id: form.value.national_id?.trim() || null,
      employer: form.value.employer?.trim() || null,
      notes: form.value.notes?.trim() || null,
      assigned_agent_id: form.value.assigned_agent_id
    }

    if (props.client) {
      await updateClient(props.client.id, data)
      showToast('Client updated successfully')
    } else {
      await createClient(data)
      showToast('Client created successfully')
    }

    emit('saved')
  } catch (err) {
    const errorMsg = err.response?.data?.error || 'Failed to save client'
    submitError.value = errorMsg
    
    // Show user-friendly messages
    if (errorMsg.includes('invalid agent') || errorMsg.includes('Invalid agent')) {
      submitError.value = 'Please select a valid agent'
    } else if (errorMsg.includes('only assign')) {
      submitError.value = 'You can only assign clients to agents under you'
    }
  } finally {
    submitting.value = false
  }
}

const showToast = (message) => {
  if (!process.client) return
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
    if (document.body.contains(toast)) {
      document.body.removeChild(toast)
    }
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
.form-group input[type="tel"],
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 0.875rem;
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
