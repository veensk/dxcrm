import { defineStore } from 'pinia'
import { getCustomers } from '../api/customer'

export const useCustomerStore = defineStore('customer', {
  state: () => ({
    list: []
  }),

  actions: {
    async load() {
      const res = await getCustomers()
      this.list = res.data.data
    }
  }
})