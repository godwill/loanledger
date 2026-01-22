<template>
  <div class="client-detail">
    <div v-if="loading">Loading...</div>
    <div v-else>
      <div class="page-header">
        <h1>{{ client.full_name }}</h1>
        <button @click="showLoanModal = true" class="btn-primary">Create Loan</button>
      </div>

      <div class="client-info">
        <h2>Client Information</h2>
        <table class="info-table">
          <tr><td>Phone:</td><td>{{ client.phone || '-' }}</td></tr>
          <tr><td>National ID:</td><td>{{ client.national_id || '-' }}</td></tr>
          <tr><td>Employer:</td><td>{{ client.employer || '-' }}</td></tr>
          <tr><td>Notes:</td><td>{{ client.notes || '-' }}</td></tr>
        </table>
      </div>

      <div class="loans-section">
        <h2>Loan History</h2>
        <table class="data-table">
          <thead>
            <tr>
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
              <td>{{ formatCurrency(loan.principal_amount) }}</td>
              <td>{{ formatCurrency(loan.total_due) }}</td>
              <td>{{ formatCurrency(loan.balance) }}</td>
              <td>{{ loan.status }}</td>
              <td>{{ formatDate(loan.start_date) }}</td>
              <td>
                <button @click="viewLoan(loan.id)" class="btn-link">View</button>
                <button @click="recordPayment(loan.id)" class="btn-link">Record Payment</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Create Loan Modal -->
    <div v-if="showLoanModal" class="modal">
      <div class="modal-content">
        <h2>Create Loan</h2>
        <form @submit.prevent="createLoan">
          <div class="form-group">
            <label>Principal Amount *</label>
            <input v-model.number="newLoan.principal_amount" type="number" step="0.01" required />
          </div>
          <div class="form-group">
            <label>Interest Type *</label>
            <select v-model="newLoan.interest_type" required>
              <option value="flat">Flat</option>
              <option value="percent">Percent</option>
            </select>
          </div>
          <div class="form-group">
            <label>Interest Value *</label>
            <input v-model.number="newLoan.interest_value" type="number" step="0.01" required />
          </div>
          <div class="form-group">
            <label>Start Date *</label>
            <input v-model="newLoan.start_date" type="date" required />
          </div>
          <div class="form-group">
            <label>Term Count *</label>
            <input v-model.number="newLoan.term_count" type="number" required />
          </div>
          <div class="form-group">
            <label>Term Unit *</label>
            <select v-model="newLoan.term_unit" required>
              <option value="weeks">Weeks</option>
              <option value="months">Months</option>
            </select>
          </div>
          <div class="form-group">
            <label>Repayment Frequency *</label>
            <select v-model="newLoan.repayment_frequency" required>
              <option value="weekly">Weekly</option>
              <option value="monthly">Monthly</option>
              <option value="manual">Manual</option>
            </select>
          </div>
          <div class="form-group">
            <label>Notes</label>
            <textarea v-model="newLoan.notes"></textarea>
          </div>
          <div class="form-actions">
            <button type="button" @click="showLoanModal = false" class="btn-secondary">Cancel</button>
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

const route = useRoute()
const { $api } = useNuxtApp()
const client = ref({})
const loans = ref([])
const loading = ref(true)
const showLoanModal = ref(false)
const newLoan = ref({
  client_id: '',
  principal_amount: 0,
  interest_type: 'flat',
  interest_value: 0,
  start_date: new Date().toISOString().split('T')[0],
  term_count: 1,
  term_unit: 'months',
  repayment_frequency: 'monthly',
  notes: ''
})

onMounted(async () => {
  await loadClient()
  await loadLoans()
})

const loadClient = async () => {
  try {
    const response = await $api.get(`/clients/${route.params.id}`)
    client.value = response.data
  } catch (err) {
    console.error('Failed to load client:', err)
  } finally {
    loading.value = false
  }
}

const loadLoans = async () => {
  try {
    const response = await $api.get(`/loans?client_id=${route.params.id}`)
    loans.value = response.data
  } catch (err) {
    console.error('Failed to load loans:', err)
  }
}

const createLoan = async () => {
  try {
    newLoan.value.client_id = route.params.id
    const loanData = {
      ...newLoan.value,
      start_date: new Date(newLoan.value.start_date).toISOString()
    }
    await $api.post('/loans', loanData)
    showLoanModal.value = false
    newLoan.value = { ...newLoan.value, principal_amount: 0, interest_value: 0, notes: '' }
    await loadLoans()
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to create loan')
  }
}

const viewLoan = (id) => {
  navigateTo(`/loans/${id}`)
}

const recordPayment = (loanId) => {
  navigateTo(`/payments/create?loan_id=${loanId}`)
}

const formatCurrency = (amount) => {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'BWP' }).format(amount)
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleDateString()
}
</script>

<style scoped>
.client-info, .loans-section {
  background: white;
  padding: 1.5rem;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  margin-bottom: 1.5rem;
}

.info-table {
  width: 100%;
}

.info-table td {
  padding: 0.5rem;
  border-bottom: 1px solid #eee;
}

.info-table td:first-child {
  font-weight: 600;
  width: 150px;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 1rem;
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
  margin-right: 1rem;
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
