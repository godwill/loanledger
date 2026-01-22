<template>
  <div class="admin-layout">
    <aside class="sidebar">
      <div class="sidebar-header">
        <h2>LoanLedger</h2>
      </div>
      <nav class="sidebar-nav">
        <NuxtLink to="/admin/dashboard" class="nav-item">
          <span>Dashboard</span>
        </NuxtLink>
        <NuxtLink to="/admin/clients" class="nav-item">
          <span>Clients</span>
        </NuxtLink>
        <NuxtLink to="/admin/loans" class="nav-item">
          <span>Loans</span>
        </NuxtLink>
        <NuxtLink to="/admin/payments" class="nav-item">
          <span>Payments</span>
        </NuxtLink>
        <NuxtLink to="/admin/overdue" class="nav-item">
          <span>Overdue</span>
        </NuxtLink>
        <NuxtLink to="/admin/reports" class="nav-item">
          <span>Reports</span>
        </NuxtLink>
        <NuxtLink v-if="user?.role === 'owner' || user?.role === 'manager'" to="/admin/agents" class="nav-item">
          <span>Agents</span>
        </NuxtLink>
        <NuxtLink to="/admin/settings" class="nav-item">
          <span>Settings</span>
        </NuxtLink>
      </nav>
    </aside>
    
    <div class="main-wrapper">
      <header class="topbar">
        <div class="topbar-content">
          <div class="topbar-left">
            <h1 class="page-title">{{ pageTitle }}</h1>
          </div>
          <div class="topbar-right">
            <span class="data-status">Online</span>
            <span class="user-info">{{ user?.name }} ({{ user?.role }})</span>
            <button @click="logout" class="logout-btn">Logout</button>
          </div>
        </div>
      </header>
      
      <main class="admin-content">
        <slot />
      </main>
    </div>
  </div>
</template>

<script setup>
const user = ref(null)
const pageTitle = ref('Admin')

onMounted(() => {
  if (!process.client) return
  
  const userStr = localStorage.getItem('user')
  if (userStr) {
    user.value = JSON.parse(userStr)
  } else {
    navigateTo('/')
    return
  }
  
  // Set page title based on route
  const route = useRoute()
  const titles = {
    '/admin/dashboard': 'Dashboard',
    '/admin/clients': 'Clients',
    '/admin/loans': 'Loans',
    '/admin/payments': 'Payments',
    '/admin/overdue': 'Overdue Loans',
    '/admin/reports': 'Reports',
    '/admin/agents': 'Agents',
    '/admin/settings': 'Settings'
  }
  pageTitle.value = titles[route.path] || 'Admin'
})

watch(() => useRoute().path, (path) => {
  if (!process.client) return
  const titles = {
    '/admin/dashboard': 'Dashboard',
    '/admin/clients': 'Clients',
    '/admin/loans': 'Loans',
    '/admin/payments': 'Payments',
    '/admin/overdue': 'Overdue Loans',
    '/admin/reports': 'Reports',
    '/admin/agents': 'Agents',
    '/admin/settings': 'Settings'
  }
  pageTitle.value = titles[path] || 'Admin'
}, { immediate: true })

const logout = () => {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  navigateTo('/')
}
</script>

<style scoped>
.admin-layout {
  display: flex;
  min-height: 100vh;
  background-color: #f5f5f5;
}

.sidebar {
  width: 240px;
  background-color: #2c3e50;
  color: white;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.sidebar-header {
  padding: 1.5rem 1rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.sidebar-header h2 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 600;
}

.sidebar-nav {
  flex: 1;
  padding: 1rem 0;
}

.nav-item {
  display: block;
  padding: 0.75rem 1.5rem;
  color: rgba(255, 255, 255, 0.8);
  text-decoration: none;
  transition: background-color 0.2s;
}

.nav-item:hover {
  background-color: rgba(255, 255, 255, 0.1);
  color: white;
}

.nav-item.router-link-active {
  background-color: rgba(255, 255, 255, 0.15);
  color: white;
  font-weight: 500;
}

.main-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.topbar {
  background-color: white;
  border-bottom: 1px solid #e0e0e0;
  padding: 0;
  flex-shrink: 0;
}

.topbar-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem 2rem;
}

.topbar-left {
  flex: 1;
}

.page-title {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 600;
  color: #333;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.data-status {
  padding: 0.25rem 0.75rem;
  background-color: #28a745;
  color: white;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 500;
}

.user-info {
  font-size: 0.875rem;
  color: #666;
}

.logout-btn {
  background-color: #dc3545;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.875rem;
}

.logout-btn:hover {
  background-color: #c82333;
}

.admin-content {
  flex: 1;
  overflow-y: auto;
  padding: 2rem;
}
</style>
