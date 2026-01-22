<template>
  <div class="loan-detail">
    <div v-if="loading">Loading...</div>
    <div v-else>
      <h1>Loan Details</h1>
      
      <div class="loan-info">
        <h2>Loan Information</h2>
        <table class="info-table">
          <tr><td>Client:</td><td>{{ clientName }}</td></tr>
          <tr><td>Principal:</td><td>{{ formatCurrency(loan.principal_amount) }}</td></tr>
          <tr><td>Interest Type:</td><td>{{ loan.interest_type }}</td></tr>
          <tr><td>Interest Value:</td><td>{{ loan.interest_value }}</td></tr>
          <tr><td>Total Due:</td><td>{{ formatCurrency(loan.total_due) }}</td></tr>
          <tr><td>Balance:</td><td>{{ formatCurrency(loan.balance) }}</td></tr>
          <tr><td>Status:</td><td>{{ loan.status }}</td></tr>
          <tr><td>Start Date:</td><td>{{ formatDate(loan.start_date) }}</td></tr>
          <tr><td>Due Date:</td><td>{{ loan.due_date ? formatDate(loan.due_date) : '-' }}</td></tr>
        </table>
      </div>

      <div class="payments-section">
        <h2>Payment History</h2>
        <button @click="recordPayment" class="btn-primary">Record Payment</button>
        <table class="data-table">
          <thead>
            <tr>
              <th>Date</th>
              <th>Amount</th>
              <th>Method</th>
              <th>Reference</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="payment in payments" :key="payment.id">
              <td>{{ formatDate(payment.paid_at) }}</td>
              <td>{{ formatCurrency(payment.amount) }}</td>
              <td>{{ payment.method }}</td>
              <td>{{ payment.reference || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="userRole === 'owner' || userRole === 'manager'" class="status-section">
        <h2>Update Status</h2>
        <select v-model="newStatus" @change="updateStatus">
          <option value="">Select Status</option>
          <option value="active">Active</option>
          <option value="settled">Settled</option>
          <option value="overdue">Overdue</option>
          <option value="written_off">Written Off</option>
        </select>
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
const loan = ref({})
const payments = ref([])
const clientName = ref('')
const loading = ref(true)
const newStatus = ref('')
const userRole = ref('')

onMounted(async () => {
  const user = JSON.parse(localStorage.getItem('user') || '{}')
  userRole.value = user.role
  await loadLoan()
  await loadPayments()
})

const loadLoan = async () => {
  try {
    const response = await $api.get(`/loans/${route.params.id}`)
    loan.value = response.data
    await loadClientName(loan.value.client_id)
  } catch (err) {
    console.error('Failed to load loan:', err)
  } finally {
    loading.value = false
  }
}

const loadClientName = async (clientId) => {
  try {
    const response = await $api.get(`/clients/${clientId}`)
    clientName.value = response.data.full_name
  } catch (err) {
    console.error('Failed to load client:', err)
  }
}

const loadPayments = async () => {
  try {
    const response = await $api.get(`/payments?loan_id=${route.params.id}`)
    payments.value = response.data
  } catch (err) {
    console.error('Failed to load payments:', err)
  }
}

const recordPayment = () => {
  navigateTo(`/payments/create?loan_id=${route.params.id}`)
}

const updateStatus = async () => {
  if (!newStatus.value) return
  try {
    await $api.put(`/loans/${route.params.id}/status`, { status: newStatus.value })
    await loadLoan()
    newStatus.value = ''
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to update status')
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
.loan-info, .payments-section, .status-section {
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
  margin-bottom: 1rem;
}
</style>
