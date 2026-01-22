export default defineNuxtRouteMiddleware((to, from) => {
  const token = localStorage.getItem('token')
  
  if (!token && to.path !== '/') {
    return navigateTo('/')
  }
  
  if (token && to.path === '/') {
    return navigateTo('/dashboard')
  }
})
