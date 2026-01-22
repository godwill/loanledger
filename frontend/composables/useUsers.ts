import { api, getErrorMessage } from '~/utils/api'

export interface User {
  id: string
  name: string
  email: string
  role: 'owner' | 'manager' | 'agent'
  manager_id?: string | null
  active: boolean
  created_at: string
  updated_at: string
}

export interface CreateUserRequest {
  name: string
  email: string
  password?: string
  role: 'owner' | 'manager' | 'agent'
  manager_id?: string | null
}

export interface UpdateUserRequest {
  name?: string
  email?: string
  password?: string
  role?: 'owner' | 'manager' | 'agent'
  manager_id?: string | null
  active?: boolean
}

export const useUsers = () => {
  const users = ref<User[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchUsers = async (params?: { q?: string; role?: string; manager_id?: string }) => {
    loading.value = true
    error.value = null
    
    try {
      const queryParams = new URLSearchParams()
      if (params?.q) queryParams.append('q', params.q)
      if (params?.role) queryParams.append('role', params.role)
      if (params?.manager_id) queryParams.append('manager_id', params.manager_id)
      
      const url = `/users${queryParams.toString() ? '?' + queryParams.toString() : ''}`
      const response = await api.get<User[]>(url)
      users.value = response.data
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  const fetchManagers = async () => {
    try {
      const response = await api.get<User[]>(`/users?role=manager`)
      return response.data.filter(u => u.active)
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    }
  }

  const createUser = async (data: CreateUserRequest) => {
    loading.value = true
    error.value = null
    
    try {
      const response = await api.post<User>('/users', data)
      users.value.unshift(response.data)
      return response.data
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  const updateUser = async (id: string, data: UpdateUserRequest) => {
    loading.value = true
    error.value = null
    
    try {
      const response = await api.put<User>(`/users/${id}`, data)
      const index = users.value.findIndex(u => u.id === id)
      if (index !== -1) {
        users.value[index] = response.data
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
    users,
    loading,
    error,
    fetchUsers,
    fetchManagers,
    createUser,
    updateUser
  }
}
