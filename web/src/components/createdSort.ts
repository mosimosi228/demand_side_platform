import type { FilterConfig } from '@/components/DataTable.vue'

/** Сортировка списка по дате создания: по умолчанию сначала новые. */
export function createdSortFilter(): FilterConfig {
  return {
    key: 'sort',
    type: 'sort',
    label: 'Сортировка',
    required: true,
    sortKey: 'created_at',
    defaultValue: 'desc',
    options: [
      { value: 'desc', title: 'Сначала новые' },
      { value: 'asc', title: 'Сначала старые' },
    ],
  }
}
