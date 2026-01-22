<template>
  <div class="create-payment">
    <h1>Record Payment</h1>
    <form @submit.prevent="createPayment">
      <div class="form-group">
        <label>Loan ID *</label>
        <input v-model="payment.loan_id" required />
      </div>
      <div class="form-group">
        <label>Amount *</label>
        <input v-model.number="payment.amount" type="number" step="0.01" required />
      </div>
      <div class="form-group">
        <label>Payment Date *</label>
        <input v-model="payment.paid_at" type="datetime-local" required />
      </div>
      <div class="form-group">
        <label>Method *</label>
        <select v-model="payment.method" required>
          <option value="cash">Cash</option>
          <option value="eft">EFT</option>
          <option value="mobile">Mobile</option>
          <option value="other">Other</option>
        </select>
      </div>
      <div class="form-group">
        <label>Reference</label>
        <input v-model="payment.reference" />
      </div>
      <div class="form-group">
        <label>Notes</label>
        <textarea v-model="payment.notes"></textarea>
      </div>
      <div class="form-actions">
        <button type="button" @click="$router.back()" class="btn-secondary">Cancel</button>
        <button type="submit" class="btn-primary">Record Payment</button>
      </div>
    </form>
  </div>
</template>

<script setup>
definePageMeta({
  middleware: 'auth',
  layout: 'default'
})

const route = useRoute()
const router = useRouter()
const { $api } = useNuxtApp()
const payment = ref({
  loan_id: route.query.loan_id || '',
  amount: 0,
  paid_at: new Date().toISOString().slice(0, 16),
  method: 'cash',
  reference: '',
  notes: ''
})

const createPayment = async () => {
  try {
    const paymentData = {
      ...payment.value,
      paid_at: new Date(payment.value.paid_at).toISOString()
    }
    await $api.post('/payments', paymentData)
    router.push(`/loans/${payment.value.loan_id}`)
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to record payment')
  }
}
</script>

<style scoped>
.create-payment {
  max-width: 600px;
  background: white;
  padding: 2rem;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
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

.btn-primary {
  background-color: #007bff;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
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
