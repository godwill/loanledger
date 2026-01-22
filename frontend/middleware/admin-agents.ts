export default defineNuxtRouteMiddleware((to, from) => {
  const userStr = localStorage.getItem('user')
  if (!userStr) {
    return navigateTo('/')
  }

  const user = JSON.parse(userStr)
  
  // Only Owner and Manager can access agents page
  if (user.role !== 'owner' && user.role !== 'manager') {
    // Redirect to dashboard or show 403
    return navigateTo('/admin/dashboard')
  }
})
