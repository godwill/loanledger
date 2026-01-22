import { api, getErrorMessage } from '~/utils/api'

export interface AssignableAgent {
  id: string
  name: string
}

export const useAssignableAgents = () => {
  const agents = ref<AssignableAgent[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchAgents = async () => {
    loading.value = true
    error.value = null
    
    try {
      const response = await api.get<AssignableAgent[]>('/agents/assignable')
      agents.value = response.data
      return response.data
    } catch (err: any) {
      error.value = getErrorMessage(err)
      throw err
    } finally {
      loading.value = false
    }
  }

  return {
    agents,
    loading,
    error,
    fetchAgents
  }
}
