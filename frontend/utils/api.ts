export function getApiBase() {
  if (process.client) {
    return useRuntimeConfig().public.apiBase || 'http://localhost:8000/api'
  }
  return 'http://localhost:8000/api'
}

export interface ApiError {
  error: string
  status?: number
}

export async function apiRequest<T>(
  method: string,
  url: string,
  data?: any
): Promise<{ data: T }> {
  const token = process.client ? localStorage.getItem('token') : null
  const headers: Record<string, string> = {
    'Content-Type': 'application/json'
  }
  
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  try {
    const apiBase = getApiBase()
    const response = await fetch(`${apiBase}${url}`, {
      method,
      headers,
      body: data ? JSON.stringify(data) : undefined
    })

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Request failed' }))
      throw { response: { data: error }, status: response.status } as ApiError
    }

    return { data: await response.json() }
  } catch (err: any) {
    if (err.response) {
      throw err
    }
    throw { response: { data: { error: 'Network error' } }, status: 0 } as ApiError
  }
}

export const api = {
  get: <T>(url: string) => apiRequest<T>('GET', url),
  post: <T>(url: string, data?: any) => apiRequest<T>('POST', url, data),
  put: <T>(url: string, data?: any) => apiRequest<T>('PUT', url, data),
  delete: <T>(url: string) => apiRequest<T>('DELETE', url),
}

export function getErrorMessage(error: any): string {
  if (error?.response?.data?.error) {
    return error.response.data.error
  }
  if (error?.message) {
    return error.message
  }
  return 'An unexpected error occurred'
}
