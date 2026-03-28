<template>
  <div style="padding:20px">
    <el-button type="primary" @click="openDialog()">新增客户</el-button>

    <el-table :data="list" style="margin-top:20px">
      <el-table-column prop="name" label="姓名"/>
      <el-table-column prop="phone" label="电话"/>
      <el-table-column prop="company" label="公司"/>
      <el-table-column prop="status" label="状态"/>
      <el-table-column label="操作">
        <template #default="scope">
          <el-button @click="edit(scope.row)">编辑</el-button>
          <el-button type="danger" @click="remove(scope.row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="visible" title="客户">
      <el-form :model="form">
        <el-input v-model="form.name" placeholder="姓名"/>
        <el-input v-model="form.phone" placeholder="电话"/>
        <el-input v-model="form.company" placeholder="公司"/>
      </el-form>

      <template #footer>
        <el-button @click="visible=false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getCustomers, createCustomer, updateCustomer, deleteCustomer } from '../api/customer'
import { ElMessageBox } from 'element-plus'

const list = ref([])
const visible = ref(false)
const form = ref({})

const load = async () => {
  const res = await getCustomers()
  list.value = res.data.data
}

const openDialog = () => {
  form.value = {}
  visible.value = true
}

const edit = (row) => {
  form.value = { ...row }
  visible.value = true
}

const save = async () => {
  if (form.value.id) {
    await updateCustomer(form.value.id, form.value)
  } else {
    await createCustomer(form.value)
  }
  visible.value = false
  load()
}

const remove = (id) => {
  ElMessageBox.confirm('确认删除？').then(async () => {
    await deleteCustomer(id)
    load()
  })
}

onMounted(load)
</script>