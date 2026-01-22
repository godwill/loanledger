<template>
  <div class="reports-page">
    <h1>Reports</h1>
    
    <div class="reports-grid">
      <div class="report-card">
        <h2>Overdue Loans</h2>
        <button @click="viewOverdue" class="btn-primary">View Report</button>
      </div>
      
      <div class="report-card">
        <h2>Collections Report</h2>
        <div class="form-group">
          <label>Start Date</label>
          <input v-model="collectionsStart" type="date" />
        </div>
        <div class="form-group">
          <label>End Date</label>
          <input v-model="collectionsEnd" type="date" />
        </div>
        <button @click="viewCollections" class="btn-primary">View Report</button>
      </div>
      
      <div class="report-card">
        <h2>Client Statement</h2>
        <div class="form-group">
          <label>Client ID</label>
          <input v-model="clientId" />
        </div>
        <button @click="viewClientStatement" class="btn-primary">View Statement</button>
      </div>
    </div>

    <div v-if="reportData" class="report-display">
      <div class="report-header">
        <h2>{{ reportTitle }}</h2>
        <button @click="printReport" class="btn-primary">Print</button>
      </div>
      <div class="report-content" id="printable">
        <pre>{{ JSON.stringify(reportData, null, 2) }}</pre>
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
const reportData = ref(null)
const reportTitle = ref('')
const collectionsStart = ref('')
const collectionsEnd = ref('')
const clientId = ref('')

const viewOverdue = async () => {
  try {
    const response = await $api.get('/reports/overdue')
    reportData.value = response.data
    reportTitle.value = 'Overdue Loans Report'
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to load report')
  }
}

const viewCollections = async () => {
  try {
    const params = new URLSearchParams()
    if (collectionsStart.value) params.append('start_date', collectionsStart.value)
    if (collectionsEnd.value) params.append('end_date', collectionsEnd.value)
    const response = await $api.get(`/reports/collections?${params.toString()}`)
    reportData.value = response.data
    reportTitle.value = 'Collections Report'
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to load report')
  }
}

const viewClientStatement = async () => {
  if (!clientId.value) {
    alert('Please enter a client ID')
    return
  }
  try {
    const response = await $api.get(`/reports/client-statement/${clientId.value}`)
    reportData.value = response.data
    reportTitle.value = 'Client Statement'
  } catch (err) {
    alert(err.response?.data?.error || 'Failed to load statement')
  }
}

const printReport = () => {
  const printContent = document.getElementById('printable').innerHTML
  const originalContent = document.body.innerHTML
  document.body.innerHTML = printContent
  window.print()
  document.body.innerHTML = originalContent
  location.reload()
}
</script>

<style scoped>
.reports-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.report-card {
  background: white;
  padding: 1.5rem;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.report-card h2 {
  margin-bottom: 1rem;
  font-size: 1.2rem;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.form-group input {
  width: 100%;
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
}

.report-display {
  background: white;
  padding: 2rem;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.report-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.report-content {
  background: #f8f9fa;
  padding: 1rem;
  border-radius: 4px;
  max-height: 600px;
  overflow-y: auto;
}

@media print {
  .report-content {
    max-height: none;
    overflow: visible;
  }
}
</style>
