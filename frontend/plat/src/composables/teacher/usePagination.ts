import { ref } from 'vue'
import type { Ref } from 'vue'

export interface PaginationParams {
  page: number
  pageSize: number
  [key: string]: any
}

export interface PaginationResult<T> {
  list: T[]
  total: number
}

export function usePagination<T>(
  fetchFn: (params: PaginationParams) => Promise<PaginationResult<T>>
) {
  const loading = ref(false)
  const data: Ref<T[]> = ref([])
  const total = ref(0)
  const currentPage = ref(1)
  const pageSize = ref(10)
  const error = ref<Error | null>(null)

  const loadData = async (extraParams: Record<string, any> = {}) => {
    try {
      loading.value = true
      const params = {
        page: currentPage.value,
        pageSize: pageSize.value,
        ...extraParams
      }
      const res = await fetchFn(params)
      data.value = res.list
      total.value = res.total
    } catch (err) {
      error.value = err as Error
    } finally {
      loading.value = false
    }
  }

  const handlePageChange = (page: number) => {
    currentPage.value = page
    loadData()
  }

  const handleSizeChange = (size: number) => {
    pageSize.value = size
    currentPage.value = 1
    loadData()
  }

  return {
    loading,
    data,
    total,
    currentPage,
    pageSize,
    error,
    loadData,
    handlePageChange,
    handleSizeChange
  }
}
