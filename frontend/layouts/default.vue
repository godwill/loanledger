<template>
  <div class="layout">
    <header class="header">
      <div class="header-content">
        <h1>LoanLedger</h1>
        <nav>
          <NuxtLink to="/dashboard">Dashboard</NuxtLink>
          <NuxtLink to="/clients">Clients</NuxtLink>
          <NuxtLink to="/loans">Loans</NuxtLink>
          <NuxtLink to="/payments">Payments</NuxtLink>
          <NuxtLink to="/reports">Reports</NuxtLink>
          <NuxtLink v-if="user?.role === 'owner'" to="/users">Users</NuxtLink>
          <span class="user-info">{{ user?.name }} ({{ user?.role }})</span>
          <button @click="logout" class="logout-btn">Logout</button>
        </nav>
      </div>
    </header>
    <main class="main-content">
      <slot />
    </main>
  </div>
</template>

<script setup>
const user = ref(null)

onMounted(() => {
  const userStr = localStorage.getItem('user')
  if (userStr) {
    user.value = JSON.parse(userStr)
  }
})

const logout = () => {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  navigateTo('/')
}
</script>

<style scoped>
.layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  background-color: #2c3e50;
  color: white;
  padding: 1rem 0;
}

.header-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header h1 {
  font-size: 1.5rem;
  margin: 0;
}

nav {
  display: flex;
  gap: 1rem;
  align-items: center;
}

nav a {
  color: white;
  text-decoration: none;
  padding: 0.5rem;
  border-radius: 4px;
}

nav a:hover {
  background-color: rgba(255,255,255,0.1);
}

.user-info {
  margin-left: 1rem;
  font-size: 12px;
  opacity: 0.9;
}

.logout-btn {
  background-color: #dc3545;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
}

.logout-btn:hover {
  background-color: #c82333;
}

.main-content {
  flex: 1;
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  padding: 2rem 1rem;
}
</style>
