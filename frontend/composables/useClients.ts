import { api, getErrorMessage } from '~/utils/api'

export interface Client {
  id: string
  full_name: string
  national_id?: string | null
  phone?: string | null
  employer?: string | null
  notes?: string | null
  assigned_agent_id: string
  assigned_agent_name?: string | null
  created_at: string
  updated_at: string
}

export interface CreateClientRequest {
  full_name: string
  national_id?: string | null
  phone?: string | null
  employer?: string | null
  notes?: string | null
  assigned_agent_id: string
}

export interface UpdateClientRequest {
  full_name?: string
  national_id?: string | null
  phone?: string | null
  employer?: string | null
  notes?: string | null
  assigned_agent_id?: string | null
}

export interface ClientsResponse {
  items: Client[]
}

export const useClients = () => {
  const clients = ref<Client[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchClients = async (params?: { q?: string; agent_id?: string }) => {
    loading.value = true
    error.value = null
    
    try {
      const queryParams = new URLSearchParams()
      if (params?.q) queryParams.append('q', params.q)
      if (params?.agent_id) queryParams.append('agent_id', params.agent_id)
      
      const url = `/clients${queryParams.toString() ? '?' + queryParams.toString() : ''}`
      const response = await api.get<ClientsResponse>(url)
      clients.value = (response.data?.items || []).filter(item => item != null)
    } catch (err: any) {
      error.value = getErrorMessage(err)
      clients.value = []
      throw err
    } finally {
      loading.value = false
    }
  }

  const fetchClient = async (id: string) => {
    loading.value = true
    error.value = null
    
    try {
      const response = await api.get<Client>(`/clients/${id}`)
      return response.data
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  const createClient = async (data: CreateClientRequest) => {
    loading.value = true
    error.value = null
    
    try {
      const response = await api.post<Client>('/clients', data)
      clients.value.unshift(response.data)
      return response.data
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  const updateClient = async (id: string, data: UpdateClientRequest) => {
    loading.value = true
    error.value = null
    
    try {
      const response = await api.put<Client>(`/clients/${id}`, data)
      const index = clients.value.findIndex(c => c.id === id)
      if (index !== -1) {
        clients.value[index] = response.data
      }
      return response.data
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  return {
    clients,
    loading,
    error,
    fetchClients,
    fetchClient,
    createClient,
    updateClient
  }
}
