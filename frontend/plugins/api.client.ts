export default defineNuxtPlugin(() => {
  const apiBase = useRuntimeConfig().public.apiBase

  const api = {
    async request(method: string, url: string, data?: any) {
      const token = localStorage.getItem('token')
      const headers: Record<string, string> = {
        'Content-Type': 'application/json'
      }
      
      if (token) {
        headers['Authorization'] = `Bearer ${token}`
      }

      const response = await fetch(`${apiBase}${url}`, {
        method,
        headers,
        body: data ? JSON.stringify(data) : undefined
      })

      if (!response.ok) {
        const error = await response.json().catch(() => ({ error: 'Request failed' }))
        throw { response: { data: error }, status: response.status }
      }

      return { data: await response.json() }
    },

    get(url: string) {
      return this.request('GET', url)
    },

    post(url: string, data?: any) {
      return this.request('POST', url, data)
    },

    put(url: string, data?: any) {
      return this.request('PUT', url, data)
    },

    delete(url: string) {
      return this.request('DELETE', url)
    }
  }

  return {
    provide: {
      api
    }
  }
})
