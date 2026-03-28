import axios from 'axios'

const request = axios.create({
  baseURL: 'http://localhost:8080/api'
})

export const getCustomers = () => request.get('/customers')
export const createCustomer = (data) => request.post('/customers', data)
export const updateCustomer = (id, data) => request.put(`/customers/${id}`, data)
export const deleteCustomer = (id) => request.delete(`/customers/${id}`)